<div align="center">

# 🏦 Go Core Banking API

**A production-grade, monolithic Core Banking API built with Go**

[![Go Version](https://img.shields.io/badge/Go-1.23%2B-00ADD8?style=for-the-badge&logo=go)](https://golang.org/)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg?style=for-the-badge)](LICENSE)
[![Build](https://img.shields.io/badge/build-passing-brightgreen?style=for-the-badge&logo=github-actions)](https://github.com/fabiankaraben/go-core-banking-api)
[![Tests](https://img.shields.io/badge/tests-24%20passing-success?style=for-the-badge&logo=go)](https://github.com/fabiankaraben/go-core-banking-api)
[![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?style=for-the-badge&logo=docker)](docker-compose.yml)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-316192?style=for-the-badge&logo=postgresql)](https://www.postgresql.org/)
[![Redis](https://img.shields.io/badge/Redis-7-DC382D?style=for-the-badge&logo=redis)](https://redis.io/)
[![RabbitMQ](https://img.shields.io/badge/RabbitMQ-3.13-FF6600?style=for-the-badge&logo=rabbitmq)](https://www.rabbitmq.com/)
[![Prometheus](https://img.shields.io/badge/Prometheus-Enabled-E6522C?style=for-the-badge&logo=prometheus)](https://prometheus.io/)
[![Grafana](https://img.shields.io/badge/Grafana-Dashboard-F46800?style=for-the-badge&logo=grafana)](https://grafana.com/)

*Demonstrating Hexagonal Architecture, Transactional Outbox, Optimistic Locking, and Idempotency at production scale — with zero Cloud dependencies.*

</div>

---

## 📋 Table of Contents

- [Overview](#-overview)
- [Architecture](#-architecture)
- [Technology Stack](#-technology-stack)
- [Project Structure](#-project-structure)
- [Core Features](#-core-features)
- [API Reference](#-api-reference)
- [Getting Started](#-getting-started)
- [Configuration](#-configuration)
- [Running Tests](#-running-tests)
- [Observability](#-observability)
- [Design Decisions](#-design-decisions)

---

## 🔍 Overview

The **Go Core Banking API** is a robust monolithic backend that handles financial transactions with **strict data integrity and high concurrency safety**. It is designed as a reference implementation of enterprise backend patterns in Go, without any dependency on external Cloud Service Providers.

Key capabilities at a glance:

- **ACID-safe fund transfers** with optimistic locking to prevent race conditions
- **Idempotent transfers** via Redis-backed `Idempotency-Key` deduplication (24h TTL)
- **At-least-once message delivery** via the Transactional Outbox Pattern
- **Asynchronous side-effects** (notifications, fraud checks) via RabbitMQ consumers with Dead Letter Queues
- **Financial precision** enforced by `shopspring/decimal` — `float64` is **never** used for money
- **Full observability** with Prometheus metrics and a Grafana dashboard, all provisioned automatically

---

## 🏛️ Architecture

The system strictly adheres to **Hexagonal Architecture (Ports and Adapters)**:

```
┌─────────────────────────────────────────────────────────────────┐
│                        INBOUND ADAPTERS                         │
│            chi HTTP Handlers │ RabbitMQ Consumer Goroutines     │
└───────────────────────────┬─────────────────────────────────────┘
                            │  calls
┌───────────────────────────▼─────────────────────────────────────┐
│                      APPLICATION LAYER                          │
│        Use Cases: CreateAccount · GetAccount · Transfer         │
│        Ports (Interfaces): AccountRepository · UnitOfWork       │
│                            IdempotencyStore · MessagePublisher  │
└──────┬────────────────────────────────────────┬─────────────────┘
       │  implements                            │  implements
┌──────▼──────────────┐               ┌─────────▼───────────────┐
│    DOMAIN LAYER     │               │   OUTBOUND ADAPTERS     │
│  Account · Money    │               │  pgx Repositories       │
│  Transaction        │               │  Redis Idempotency      │
│  Domain Errors      │               │  AMQP Publisher         │
└─────────────────────┘               │  Outbox Poller          │
                                      └─────────────────────────┘
```

### Transfer Request Flow

```
Client
  │
  │  POST /api/v1/transfers
  │  Idempotency-Key: <uuid>
  ▼
chi Router → RequireIdempotencyKey middleware
  │
  ▼
TransferUseCase.Execute()
  ├─ 1. Redis SetNX  ──────── reject if duplicate key
  ├─ 2. BEGIN REPEATABLE READ transaction
  ├─ 3. GetByID(src), GetByID(dst)
  ├─ 4. src.Debit(amount) ─── domain validation
  ├─ 5. dst.Credit(amount)
  ├─ 6. UPDATE accounts WHERE version = $n  (optimistic lock)
  ├─ 7. INSERT INTO transactions
  ├─ 8. INSERT INTO outbox_messages   (Transactional Outbox)
  └─ 9. COMMIT
         │
         ▼ (async, every 5s)
      OutboxPoller
         ├─ Publish → RabbitMQ Exchange (banking.events)
         │                ├─ notification.queue  → NotificationHandler goroutine
         │                └─ fraud-check.queue   → FraudCheckHandler goroutine
         └─ MarkProcessed in DB
              ↳ on failure → DLQ (dead letter exchange)
```

### Database Schema

```
accounts
┌──────────────┬──────────────┬─────────────────────────────┐
│ id (PK)      │ customer_ref │ balance NUMERIC(19,4)       │
│ currency     │ status       │ version INTEGER (opt. lock) │
│ created_at   │ updated_at   │                             │
└──────────────┴──────────────┴─────────────────────────────┘

transactions
┌──────────────┬────────────────────┬───────────────────────┐
│ id (PK)      │ source_account_id  │ destination_account_id│
│ amount       │ currency           │ status                │
│ idempotency_key (UNIQUE)          │ created_at            │
└──────────────┴────────────────────┴───────────────────────┘

outbox_messages
┌──────────────┬────────────┬──────────────┬────────────────┐
│ id (PK)      │ exchange   │ routing_key  │ payload BYTEA  │
│ created_at   │ processed_at (nullable)   │ retry_count    │
└──────────────┴────────────┴──────────────┴────────────────┘
```

---

## 🛠️ Technology Stack

| Component | Technology | Purpose |
| :--- | :--- | :--- |
| **Language** | Go 1.23+ | Goroutines, interfaces, standard library |
| **Router** | `go-chi/chi v5` | Lightweight, idiomatic HTTP router |
| **Database** | PostgreSQL 16 | ACID-compliant relational data store |
| **DB Driver** | `jackc/pgx v5` | PostgreSQL driver and connection pool |
| **Migrations** | `golang-migrate/migrate v4` | Schema versioning |
| **Caching / KV** | Redis 7 (`redis/go-redis v9`) | Idempotency key store |
| **Messaging** | RabbitMQ 3.13 (`amqp091-go`) | Async background task broker |
| **Precision** | `shopspring/decimal` | Exact monetary arithmetic |
| **Metrics** | `prometheus/client_golang` | HTTP + business metrics |
| **Dashboards** | Grafana 10 | Visualization |
| **Testing** | `testing` + `testify` + Testcontainers-Go | Unit & integration tests |
| **Deployment** | Docker & Docker Compose | Local full-stack orchestration |

---

## 📁 Project Structure

```
go-core-banking-api/
├── cmd/
│   └── api/
│       └── main.go              # Entry point: wiring, migrations, server start
├── internal/
│   ├── domain/                  # Pure entities, value objects, domain errors
│   │   ├── account.go           #   Account entity with Debit/Credit methods
│   │   ├── transaction.go       #   Transaction entity + AMQP message payload
│   │   ├── money.go             #   Money value object (shopspring/decimal)
│   │   └── errors.go            #   Sentinel domain errors
│   ├── application/
│   │   ├── ports/
│   │   │   └── outbound.go      # Repository, IdempotencyStore, Publisher interfaces
│   │   └── usecases/
│   │       ├── create_account.go
│   │       ├── get_account.go
│   │       └── transfer.go      # Idempotent atomic transfer use case
│   └── infrastructure/
│       ├── config/
│       │   └── config.go        # Env-based configuration
│       ├── persistence/
│       │   ├── account_repo.go  # pgx account repository
│       │   ├── transaction_repo.go
│       │   ├── outbox_repo.go   # Transactional outbox repository
│       │   └── unit_of_work.go  # pgx transaction wrapper (UoW pattern)
│       ├── cache/
│       │   └── redis_idempotency.go
│       ├── messaging/
│       │   ├── setup.go         # Exchange, queue, DLQ topology declaration
│       │   ├── publisher.go     # AMQP publisher
│       │   ├── consumer.go      # Goroutine-based consumers
│       │   └── outbox_poller.go # Polls DB outbox → publishes → marks processed
│       └── http/
│           ├── router.go        # chi router with all routes
│           ├── account_handler.go
│           ├── transfer_handler.go
│           ├── middleware.go    # Prometheus metrics, logging, idempotency check
│           └── helpers.go
├── migrations/
│   ├── 000001_create_accounts_table.{up,down}.sql
│   ├── 000002_create_transactions_table.{up,down}.sql
│   └── 000003_create_outbox_messages_table.{up,down}.sql
├── configs/
│   ├── prometheus.yml
│   └── grafana/provisioning/datasources/prometheus.yml
├── docker-compose.yml
├── Dockerfile
└── system-specs/
    └── system-design.md
```

---

## ✨ Core Features

### 💰 Account Management
- `POST /api/v1/accounts` — create account with optional initial deposit
- `GET /api/v1/accounts/{id}` — retrieve account details and current balance

### 🔄 Internal Transfers
- `POST /api/v1/transfers` — atomic debit/credit between two accounts
- Requires `Idempotency-Key` header; duplicate requests within 24h return `409 Conflict`
- Returns `422 Unprocessable Entity` for insufficient funds or blocked accounts

### 🔒 Optimistic Locking
Every `accounts` row carries a `version` column. `UPDATE ... WHERE version = $n` ensures concurrent writers detect conflicts and retry rather than silently overwriting each other's changes.

### 📬 Transactional Outbox
After a successful transfer commit, an `outbox_messages` row is inserted **within the same database transaction**. A background poller reads and publishes unprocessed messages to RabbitMQ every 5 seconds, guaranteeing at-least-once delivery even if the broker is temporarily unavailable.

### ☠️ Dead Letter Queues
`notification.queue` and `fraud-check.queue` are both configured with a `x-dead-letter-exchange`. Undeliverable or repeatedly-failing messages are routed to `notification.dlq` / `fraud-check.dlq` for inspection.

---

## 📡 API Reference

### Create Account

```http
POST /api/v1/accounts
Content-Type: application/json

{
  "customer_ref": "cust-abc123",
  "initial_deposit": "1000.00",
  "currency": "USD"
}
```

**Response `201 Created`:**
```json
{
  "account": {
    "id": "a1b2c3d4-...",
    "customer_ref": "cust-abc123",
    "balance": "1000",
    "currency": "USD",
    "status": "ACTIVE",
    "version": 1,
    "created_at": "2026-03-15T12:00:00Z",
    "updated_at": "2026-03-15T12:00:00Z"
  }
}
```

### Get Account

```http
GET /api/v1/accounts/{id}
```

**Response `200 OK`:** Returns the full `Account` object.

### Create Transfer

```http
POST /api/v1/transfers
Content-Type: application/json
Idempotency-Key: 550e8400-e29b-41d4-a716-446655440000

{
  "source_account_id": "src-uuid",
  "destination_account_id": "dst-uuid",
  "amount": "250.00",
  "currency": "USD"
}
```

**Response `201 Created`:**
```json
{
  "transaction": {
    "id": "txn-uuid",
    "source_account_id": "src-uuid",
    "destination_account_id": "dst-uuid",
    "amount": "250",
    "currency": "USD",
    "status": "COMPLETED",
    "idempotency_key": "550e8400-...",
    "created_at": "2026-03-15T12:01:00Z"
  }
}
```

**Error Codes:**

| Status | Condition |
|--------|-----------|
| `400` | Missing/malformed body, `Idempotency-Key` header absent, or invalid amount |
| `404` | Source or destination account not found |
| `409` | Duplicate `Idempotency-Key` or optimistic lock conflict |
| `422` | Insufficient funds or blocked account |

### Health Check

```http
GET /health
```

### Prometheus Metrics

```http
GET /metrics
```

---

## 🚀 Getting Started

### Prerequisites

- [Docker](https://docs.docker.com/get-docker/) and [Docker Compose](https://docs.docker.com/compose/) v2+

### Run the Full Stack

```bash
git clone https://github.com/fabiankaraben/go-core-banking-api.git
cd go-core-banking-api

docker compose up -d
```

This single command provisions **PostgreSQL**, **Redis**, **RabbitMQ** (with Management UI), **Prometheus**, **Grafana**, and the **Go API** itself. Database migrations run automatically on startup.

Wait ~15 seconds for all health checks to pass, then:

```bash
# Verify the API is up
curl http://localhost:8080/health
# {"status":"ok"}

# Create two accounts
curl -s -X POST http://localhost:8080/api/v1/accounts \
  -H 'Content-Type: application/json' \
  -d '{"customer_ref":"alice","initial_deposit":"5000.00","currency":"USD"}' | jq .

curl -s -X POST http://localhost:8080/api/v1/accounts \
  -H 'Content-Type: application/json' \
  -d '{"customer_ref":"bob","initial_deposit":"100.00","currency":"USD"}' | jq .

# Transfer funds (replace UUIDs)
curl -s -X POST http://localhost:8080/api/v1/transfers \
  -H 'Content-Type: application/json' \
  -H 'Idempotency-Key: 00000000-0000-0000-0000-000000000001' \
  -d '{
    "source_account_id": "<alice-id>",
    "destination_account_id": "<bob-id>",
    "amount": "250.00",
    "currency": "USD"
  }' | jq .
```

### Stop the Stack

```bash
docker compose down
# To also remove volumes (wipes data):
docker compose down -v
```

---

## ⚙️ Configuration

All configuration is provided via **environment variables**. Defaults are suitable for the Docker Compose setup.

| Variable | Default | Description |
| :--- | :--- | :--- |
| `SERVER_PORT` | `8080` | HTTP server port |
| `DB_HOST` | `localhost` | PostgreSQL host |
| `DB_PORT` | `5432` | PostgreSQL port |
| `DB_USER` | `banking` | PostgreSQL user |
| `DB_PASSWORD` | `banking` | PostgreSQL password |
| `DB_NAME` | `banking` | PostgreSQL database name |
| `REDIS_ADDR` | `localhost:6379` | Redis address |
| `REDIS_PASSWORD` | _(empty)_ | Redis password |
| `RABBITMQ_URL` | `amqp://guest:guest@localhost:5672/` | RabbitMQ AMQP URL |
| `MIGRATIONS_PATH` | `migrations` | Path to SQL migration files |

---

## 🧪 Running Tests

### Unit Tests (no Docker required)

Unit tests cover the **domain layer** and **application use cases** using in-memory stubs. They run instantly without any external dependencies.

```bash
go test ./internal/domain/... ./internal/application/... -v
```

Expected output: **24 tests, all PASS**.

```
ok  github.com/fabiankaraben/go-core-banking-api/internal/domain          (cached)
ok  github.com/fabiankaraben/go-core-banking-api/internal/application/...  (cached)
```

### Integration Tests (requires Docker)

Integration tests use **Testcontainers-Go** to spin up an ephemeral PostgreSQL container, apply all migrations, and run real repository and use-case tests against it.

```bash
go test ./internal/infrastructure/persistence/... -v -timeout 120s
```

> **Note:** The first run downloads the `postgres:16-alpine` image. Subsequent runs use the cached image and start in seconds.

### All Tests

```bash
go test ./... -timeout 120s
```

### Test Coverage

```bash
go test ./... -coverprofile=coverage.out -timeout 120s
go tool cover -html=coverage.out
```

---

## 📊 Observability

Once the stack is running (`docker compose up -d`):

| Service | URL | Credentials |
| :--- | :--- | :--- |
| **API** | http://localhost:8080 | — |
| **Prometheus** | http://localhost:9090 | — |
| **Grafana** | http://localhost:3000 | `admin` / `admin` |
| **RabbitMQ Management** | http://localhost:15672 | `guest` / `guest` |

The Prometheus datasource is **auto-provisioned** in Grafana. Navigate to *Explore* and query metrics such as:

```promql
rate(http_requests_total[1m])
http_request_duration_seconds_bucket
```

---

## 🧠 Design Decisions

### Why Hexagonal Architecture?
Decoupling domain logic from infrastructure means use cases can be tested with fast, in-memory stubs — no database or broker required. Swapping PostgreSQL for another DB only requires a new adapter.

### Why Optimistic Locking over Pessimistic Locking?
`SELECT FOR UPDATE` holds row locks for the duration of the transaction, creating bottlenecks under high concurrency. Optimistic locking (`WHERE version = $n`) reads without a lock and only fails if a concurrent write occurred — much better throughput for typical transfer workloads.

### Why Transactional Outbox over Direct Publish?
Publishing to RabbitMQ and committing to PostgreSQL cannot be made atomic without distributed transactions. The Outbox pattern stores message intent in the same DB transaction as the business data, then a background poller delivers it. This guarantees at-least-once delivery without dual-write risk.

### Why `shopspring/decimal` for Money?
IEEE 754 floating-point arithmetic is unsuitable for financial calculations (`0.1 + 0.2 ≠ 0.3`). `shopspring/decimal` provides arbitrary-precision decimal arithmetic, ensuring no rounding errors accumulate across transfers.

---

<div align="center">

**Built with ❤️ in Go**

</div>
