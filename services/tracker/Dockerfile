FROM golang:1.24-alpine AS builder

WORKDIR /app

# Install build dependencies
RUN apk add --no-cache gcc musl-dev

# Copy go mod files first for layer caching
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Explicitly get missing go-ethereum packages
RUN go get github.com/ethereum/go-ethereum/core/types github.com/ethereum/go-ethereum/ethclient github.com/ethereum/go-ethereum/rpc

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux go build -o /tracker ./services/tracker/cmd

# Runtime stage
FROM alpine:3.19

RUN apk add --no-cache ca-certificates

WORKDIR /app

COPY --from=builder /tracker /app/tracker

# Create data directory for SQLite
RUN mkdir -p /app/data

ENV DB_PATH=/app/data/tracker.db

ENTRYPOINT ["/app/tracker"]
