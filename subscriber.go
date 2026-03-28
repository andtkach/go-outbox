package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

const orderCacheTTL = 24 * time.Hour

func startSubscriber(ctx context.Context, rdb *redis.Client, wg *sync.WaitGroup) {
	defer wg.Done()

	sub := rdb.PSubscribe(ctx, "*")
	defer func(sub *redis.PubSub) {
		if err := sub.Close(); err != nil {
			log.Printf("[subscriber] Failed to close Redis subscription: %v", err)
		}
	}(sub)

	ch := sub.Channel()
	log.Println("[subscriber] Listening for Redis messages...")
	for {
		select {
		case <-ctx.Done():
			log.Println("[subscriber] Stopped")
			return
		case msg, ok := <-ch:
			if !ok {
				return
			}
			log.Printf("[subscriber] channel=%s payload=%s", msg.Channel, msg.Payload)
			switch msg.Channel {
			case "orders.created":
				if err := cacheOrder(ctx, rdb, []byte(msg.Payload)); err != nil {
					log.Printf("[subscriber] Failed to cache order: %v", err)
				}
			}
		}
	}
}

func cacheOrder(ctx context.Context, rdb *redis.Client, payload []byte) error {
	var event OrderCreatedEvent
	if err := json.Unmarshal(payload, &event); err != nil {
		return fmt.Errorf("unmarshal event: %w", err)
	}

	key := fmt.Sprintf("order:%s", event.OrderID)
	if err := rdb.Set(ctx, key, payload, orderCacheTTL).Err(); err != nil {
		return fmt.Errorf("set %s: %w", key, err)
	}

	log.Printf("[subscriber] Cached order %s (TTL=%s)", event.OrderID, orderCacheTTL)
	return nil
}
