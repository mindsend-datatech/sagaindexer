.PHONY: proto proto-install test test-cover test-integration test-e2e bench build build-tracker build-analytics build-auth build-saga docker-build docker-up docker-down docker-logs certs clean lint lint-install

# Proto generation
PROTO_DIR := shared/proto
GEN_DIR := gen/proto

proto-install:
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

proto: proto-install
	mkdir -p $(GEN_DIR)/tracker/v1 $(GEN_DIR)/analytics/v1 $(GEN_DIR)/auth/v1
	protoc --go_out=$(GEN_DIR)/tracker/v1 --go_opt=paths=source_relative \
		--go-grpc_out=$(GEN_DIR)/tracker/v1 --go-grpc_opt=paths=source_relative \
		--proto_path=$(PROTO_DIR)/tracker/v1 \
		tracker.proto
	protoc --go_out=$(GEN_DIR)/analytics/v1 --go_opt=paths=source_relative \
		--go-grpc_out=$(GEN_DIR)/analytics/v1 --go-grpc_opt=paths=source_relative \
		--proto_path=$(PROTO_DIR)/analytics/v1 \
		analytics.proto
	protoc --go_out=$(GEN_DIR)/auth/v1 --go_opt=paths=source_relative \
		--go-grpc_out=$(GEN_DIR)/auth/v1 --go-grpc_opt=paths=source_relative \
		--proto_path=$(PROTO_DIR)/auth/v1 \
		auth.proto

# Testing
test:
	go test ./... -v

test-cover:
	go test ./... -coverprofile=coverage.out
	go tool cover -func=coverage.out

bench:
	go test -bench=. -benchmem ./benchmark/...

test-integration:
	go test -v -tags=integration ./integration/...

test-e2e:
	go test -v -tags=e2e ./e2e/...

# Build
build: build-tracker build-tracker-http build-analytics build-analytics-http build-auth build-saga

build-tracker:
	go build -o bin/tracker ./services/tracker/cmd

build-analytics:
	go build -o bin/analytics ./services/analytics/cmd

build-analytics-http:
	go build -o bin/analytics-http ./services/analytics/cmd/http

build-tracker-http:
	go build -o bin/tracker-http ./services/tracker/cmd/http

build-auth:
	go build -o bin/auth ./services/auth/cmd

build-saga:
	go build -o bin/saga ./services/saga/cmd

# Docker
docker-build:
	docker compose build

docker-up:
	docker compose up -d

docker-down:
	docker compose down

docker-logs:
	docker compose logs -f

# Certificates
certs:
	cd gateway/certs && ./generate.sh

# Linting
lint-install:
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@v1.55.2

lint:
	golangci-lint run ./...

# Clean
clean:
	rm -f bin/*
	rm -rf gen/proto
	rm -f coverage.out
