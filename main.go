package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	fmt.Println("[main] Go Outbox")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	postgresDSN := envOr("POSTGRES_DSN", "postgres://postgres:postgres@localhost:5432/postgres")
	redisAddr := envOr("REDIS_ADDR", "localhost:6379")

	pool, err := pgxpool.New(ctx, postgresDSN)
	if err != nil {
		log.Fatalf("[main] Unable to connect to database: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("[main] Cannot reach database: %v", err)
	}

	rdb := redis.NewClient(&redis.Options{Addr: redisAddr})
	defer func(rdb *redis.Client) {
		if err := rdb.Close(); err != nil {
			log.Printf("[main] Failed to close Redis client: %v", err)
		}
	}(rdb)

	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("[main] Cannot reach Redis: %v", err)
	}

	// Buffered so createOrder never blocks even if the publisher is mid-relay.
	notify := make(chan struct{}, 1)

	var wg sync.WaitGroup
	wg.Add(2)
	go startPublisher(ctx, pool, rdb, notify, &wg)
	go startSubscriber(ctx, rdb, &wg)

	// Drain any messages left pending from a previous run.
	notify <- struct{}{}

	quit := make(chan struct{})
	go readInput(ctx, pool, notify, quit)

	<-quit
	log.Println("[main] Shutting down...")
	cancel()
	wg.Wait()
}
