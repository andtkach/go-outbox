package main

import "github.com/google/uuid"

type Order struct {
	ID       uuid.UUID `json:"id"`
	Product  string    `json:"product"`
	Quantity int       `json:"quantity"`
}

type OrderCreatedEvent struct {
	OrderID  uuid.UUID `json:"order_id"`
	Product  string    `json:"product"`
	Quantity int       `json:"quantity"`
}

type OutboxMessage struct {
	ID         uuid.UUID
	Topic      string
	Message    []byte
	RetryCount int
}
