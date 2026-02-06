# CLAUDE.md - DeFi Liquidity Monitor (Uniswap V3)

## Project Overview
High-performance monitoring system for **Uniswap V3 Concentrated Liquidity Pools** on the **Ethereum** network. Developed as a microservices suite in **Go (Golang)** following **Domain-Driven Design (DDD)** principles to ensure scalability and service isolation.

## Tech Stack
*   **Language:** Go 1.20+.
*   **Infrastructure:** Docker & Docker Compose.
*   **API Gateway:** KrakenD.
*   **Communication:** gRPC with Protocol Buffers (internal), HTTPS/TLS (external).
*   **Databases (Hybrid Model):**
    *   **PostgreSQL:** Auth Service (Strong Consistency).
    *   **MongoDB:** Metadata & Pool information (Flexibility).
    *   **Redis:** Real-time state caching.
    *   **SQLite:** Raw on-chain log storage (High-speed local I/O).

## Core Architecture & Microservices
1.  **Tracker (Indexer) Service:** Uses `go-ethereum` to subscribe to `Swap` and `Mint` events. Implements a `log_frequency` of 12 blocks for storage checkpoints.
2.  **Analytics Service:** Computes Time-Weighted Average Price (TWAP) and tick-based liquidity distribution.
3.  **Auth Service:** Manages sessions via JWT tokens and multi-factor authentication.
4.  **Saga Orchestrator:** Manages distributed transactions across services to ensure eventual consistency if on-chain processing fails.

## Communication & Resilience Protocols
*   **Backbone:** Internal calls must use gRPC over HTTP/2 to leverage multiplexing and reduce message size by up to 70%.
*   **Security:** **Zero-Trust Architecture** with mandatory **mTLS** for inter-service communication and continuous token verification.
*   **Fault Tolerance:** Implementation of **Circuit Breaker** and **Retry** patterns with exponential backoff for all RPC/Blockchain node interactions.

## Development Workflow
Development must be **incremental** and **test-driven (TDD)**.
1.  **Step-by-Step implementation:** Develop one microservice/module at a time.
2.  **Testing Policy:** Every function must have unit tests (using Go `testing` and `testify`). Integration tests must be performed for inter-service gRPC calls.
3.  **Commit Policy:** Commit after each logic increment with a descriptive message.
4.  **Documentation:** All code blocks must contain comments explaining the technical rationale ("the why"), as required by the MBA standards.

## Execution Phases
1.  **Phase 1:** Shared `.proto` contracts and domain models.
2.  **Phase 2:** Auth Service (JWT + PostgreSQL).
3.  **Phase 3:** Tracker Service (go-ethereum + SQLite).
4.  **Phase 4:** Analytics Service (gRPC + Redis).
5.  **Phase 5:** API Gateway (KrakenD) & Zero-Trust security.
6.  **Phase 6:** Saga Orchestration for cross-service failure handling.

## Academic Requirements (USP/Esalq)
*   **Implementation of Algorithm:** The code must be part of a 50-page final report.
*   **Results Analysis:** Document gRPC performance gains and tracker stability metrics in the final discussion.
*   **Citations:** All architectural choices (e.g., Saga Pattern, gRPC) must be supported by the project's bibliographic references.
