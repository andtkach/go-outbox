# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

```bash
# Start dependencies
docker compose up -d

# Run application
go run main.go

# Build binary
go build -o go-outbox .

# Download dependencies
go mod tidy
```

The database schema must be initialized before running — apply `database.sql` to the PostgreSQL instance started by Docker Compose.

## Architecture

This is a reference implementation of the **Outbox Pattern** in Go. The entire application lives in `main.go`.

**The pattern:** When creating an order, the app atomically writes both the order and an outbox event to PostgreSQL in a single transaction. A background relay goroutine polls the outbox table every second and publishes pending messages to Redis, then marks them processed. This guarantees events are published if and only if the order was created.

**Key functions:**
- `createOrder()` — transactionally inserts into `orders` and `outbox` tables
- `relay()` — queries `outbox` for pending rows using `FOR UPDATE SKIP LOCKED` (safe for concurrent workers), publishes to Redis, marks processed
- `startRelay()` — runs `relay()` on a 1-second ticker in a goroutine

**Infrastructure (hardcoded):**
- PostgreSQL: `postgres://postgres:postgres@localhost:5432/postgres`
- Redis: `localhost:6379`

Both services are defined in `docker-compose.yml` (PostgreSQL 17, Redis 7).
