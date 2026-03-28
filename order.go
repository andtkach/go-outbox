package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func createOrder(ctx context.Context, pool *pgxpool.Pool, order Order, notify chan<- struct{}) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() {
		if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			log.Printf("[publisher] Rollback error: %v", err)
		}
	}()

	_, err = tx.Exec(ctx, "INSERT INTO orders (id, product, quantity) VALUES ($1, $2, $3)",
		order.ID, order.Product, order.Quantity)
	if err != nil {
		return err
	}

	event := OrderCreatedEvent{OrderID: order.ID, Product: order.Product, Quantity: order.Quantity}
	msg, err := json.Marshal(event)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, "INSERT INTO outbox (topic, message) VALUES ($1, $2)",
		"orders.created", msg)
	if err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return err
	}

	// Non-blocking send: if the publisher is already running, the buffered
	// channel holds the signal; if it's full, the publisher will drain anyway.
	select {
	case notify <- struct{}{}:
	default:
	}

	return nil
}

func createNewOrder(ctx context.Context, pool *pgxpool.Pool, notify chan<- struct{}) {
	order := Order{ID: uuid.New(), Product: "Super Widget", Quantity: 10}
	if err := createOrder(ctx, pool, order, notify); err != nil {
		log.Printf("[publisher]  Failed to create order: %v", err)
		return
	}
	log.Printf("[publisher]  Created order %s", order.ID)
}
