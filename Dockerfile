# Stage 1: build
FROM golang:1.26-alpine AS builder

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o go-outbox .

# Stage 2: run
FROM alpine:3

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app
COPY --from=builder /build/go-outbox .

ENTRYPOINT ["/app/go-outbox"]
