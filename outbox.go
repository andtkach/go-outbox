package main

import (
	"context"
	"errors"
	"log"
	"sync"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

// maxRetries is the number of publish attempts before a message is considered
// a poison pill and skipped so it no longer blocks messages behind it.
const maxRetries = 5

// relay publishes one pending outbox message to Redis.
// Returns true if a message was processed, false if the outbox was empty or
// all remaining messages have exceeded maxRetries.
//
// A detached context (context.WithoutCancel) is used for all DB operations so
// that a clean shutdown cannot cancel an in-flight relay and incorrectly burn
// a retry attempt on a healthy message.
func relay(ctx context.Context, pool *pgxpool.Pool, rdb *redis.Client) (bool, error) {
	dbCtx := context.WithoutCancel(ctx)

	tx, err := pool.Begin(dbCtx)
	if err != nil {
		return false, err
	}
	defer func() {
		if err := tx.Rollback(dbCtx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			log.Printf("[publisher] Rollback error: %v", err)
		}
	}()

	rows, err := tx.Query(dbCtx, `
		SELECT id, topic, message, retry_count
		FROM outbox
		WHERE state = 'pending' AND retry_count < $1
		ORDER BY created_at
		LIMIT 1
		FOR UPDATE SKIP LOCKED
	`, maxRetries)
	if err != nil {
		return false, err
	}

	var msg OutboxMessage
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			rows.Close()
			return false, err
		}
		rows.Close()
		return false, nil
	}
	if err := rows.Scan(&msg.ID, &msg.Topic, &msg.Message, &msg.RetryCount); err != nil {
		rows.Close()
		return false, err
	}
	rows.Close()

	if err := rdb.Publish(ctx, msg.Topic, msg.Message).Err(); err != nil {
		// Increment retry count. When it reaches maxRetries, mark the message as
		// 'failed' so it no longer appears in queries and can be investigated.
		_, _ = tx.Exec(dbCtx, `
			UPDATE outbox
			SET retry_count = retry_count + 1,
			    last_error  = $2,
			    state       = CASE WHEN retry_count + 1 >= $3 THEN 'failed' ELSE state END
			WHERE id = $1
		`, msg.ID, err.Error(), maxRetries)
		if commitErr := tx.Commit(dbCtx); commitErr != nil {
			log.Printf("[publisher] Failed to record retry for message %s: %v", msg.ID, commitErr)
		}
		log.Printf("[publisher] Publish failed for message %s (attempt %d/%d): %v", msg.ID, msg.RetryCount+1, maxRetries, err)
		return false, nil
	}

	_, err = tx.Exec(dbCtx, `
		UPDATE outbox SET state = 'processed', processed_at = now() WHERE id = $1
	`, msg.ID)
	if err != nil {
		return false, err
	}

	return true, tx.Commit(dbCtx)
}

// startPublisher waits for a signal on notify, then drains all pending outbox
// messages before blocking again. The channel replaces polling: createOrder
// sends a signal immediately after committing, so publishing is instantaneous.
func startPublisher(ctx context.Context, pool *pgxpool.Pool, rdb *redis.Client, notify <-chan struct{}, wg *sync.WaitGroup) {
	defer wg.Done()
	for {
		select {
		case <-ctx.Done():
			log.Println("[publisher] Publisher stopped")
			return
		case <-notify:
			for {
				processed, err := relay(ctx, pool, rdb)
				if err != nil {
					log.Printf("[publisher] Relay error: %v", err)
					break
				}
				if !processed {
					break
				}
			}
		}
	}
}
