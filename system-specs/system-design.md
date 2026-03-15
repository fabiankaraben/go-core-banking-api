# System Specification: Core Banking API (Monolithic Edition)

## 1. Project Overview
The Core Banking API is a robust, monolithic backend designed to handle financial transactions with high concurrency and strict data integrity. It demonstrates advanced enterprise patterns, asynchronous message routing, and precise financial calculations without relying on external Cloud Service Providers.

## 2. Technology Stack

| Component | Technology | Purpose |
| :--- | :--- | :--- |
| **Language** | Go 1.23+ | Core development utilizing goroutines, interfaces, and the standard library. |
| **Router** | chi (`github.com/go-chi/chi/v5`) | Lightweight, idiomatic HTTP router built on top of `net/http`. |
| **Build Tool** | Go Modules (`go.mod`) | Dependency management and build lifecycle. |
| **Database** | PostgreSQL | Single source of truth for ACID-compliant relational data. |
| **DB Driver** | pgx (`github.com/jackc/pgx/v5`) | PostgreSQL driver and connection pool. |
| **Migrations** | golang-migrate (`github.com/golang-migrate/migrate/v4`) | Database schema versioning and management. |
| **Caching/KV** | Redis (`github.com/redis/go-redis/v9`) | Distributed caching and transaction idempotency management. |
| **Messaging** | RabbitMQ (`github.com/rabbitmq/amqp091-go`) | AMQP Message Broker for reliable, asynchronous background task distribution. |
| **Testing** | `testing` (stdlib), `testify`, Testcontainers-Go | Unit testing and ephemeral container-based integration testing. |
| **Observability**| `prometheus/client_golang`, Prometheus, Grafana | Metrics collection, time-series data storage, and visual dashboards. |
| **Documentation**| OpenAPI (Swagger) via `swaggo/swag` | Automated API contract generation and interactive UI. |
| **Deployment** | Docker & Docker Compose | Containerization and local orchestration. |

## 3. Architectural Pattern
The system strictly adheres to **Hexagonal Architecture (Ports and Adapters)** to decouple the core business logic from infrastructure concerns.

* **Domain Layer:** Contains pure Go structs (`Account`, `Transaction`) and value objects (`Money`). Free from infrastructure dependencies.
* **Application Layer:** Contains Use Cases (command/query handler functions or structs) and Ports (Go interfaces for repositories and message brokers).
* **Infrastructure Layer:** Contains Adapters. Inbound adapters (chi HTTP handlers, RabbitMQ consumer goroutines) and Outbound adapters (pgx Repositories, Redis Clients, AMQP Publishers).

## 4. Core Domain & Features

* **Account Management:** Endpoints to create bank accounts, retrieve account details, and check current balances.
* **Internal Transfers:** Secure money movement between two accounts within the same banking system.
* **Financial Precision:** Strict use of `github.com/shopspring/decimal`. Native floating-point types (`float32`, `float64`) are strictly prohibited for monetary values.
* **Banker's Rounding:** All fractional calculations use `decimal.NewFromFloat` with `DivisionPrecision` and banker's rounding to prevent statistical bias.
* **Concurrency Handling:** Optimistic locking via a `version` column (`INTEGER`) on the `accounts` table, checked during `UPDATE` statements, to prevent race conditions during simultaneous transfer requests.

## 5. Advanced Infrastructure Capabilities

* **Idempotency (Redis):** Transfer endpoints require an `Idempotency-Key` header. The system checks Redis to ensure a specific transaction request is processed exactly once within a 24-hour TTL, preventing accidental double-charges.
* **Asynchronous Routing (RabbitMQ):** Following a successful PostgreSQL database commit, a `TransactionCompletedMessage` is published to a RabbitMQ Exchange.
* **Queues and Consumers:** The Exchange routes the message to specific Queues (e.g., `notification.queue`, `fraud-check.queue`). Internal goroutine-based consumer loops consume these messages to handle side-effects asynchronously without blocking the main HTTP request goroutine.
* **Dead Letter Queues (DLQ):** Configured for message processing failures. If a notification fails after multiple retries, it is routed to a DLQ for manual inspection or automated alerts.
* **Transactional Outbox Pattern:** Implemented to guarantee at-least-once delivery to RabbitMQ, ensuring the PostgreSQL transaction commit and the message publication intent are atomically tied.

## 6. Database Schema Design

The PostgreSQL database will utilize standard relational patterns for financial ledgers.

* **Table `accounts`:** Stores account UUID, customer reference, current balance (`NUMERIC(19,4)`), currency, status (ACTIVE, BLOCKED), and optimistic locking version (`INTEGER`).
* **Table `transactions`:** Stores transaction UUID, source account ID, destination account ID, amount (`NUMERIC(19,4)`), timestamp, and status (COMPLETED, FAILED).
* **Table `outbox_messages`:** Stores serialized AMQP messages pending publication to RabbitMQ to prevent the dual-write problem.

## 7. Directory Structure Convention

```
internal/
├── domain/         (Entities, Value Objects, Domain Errors)
├── application/    (Use Cases, Port interfaces: Inbound/Outbound)
└── infrastructure/ (Adapters)
    ├── http/       (chi handlers, middleware, router setup)
    ├── messaging/  (RabbitMQ publisher, consumer goroutines)
    ├── persistence/(pgx repositories)
    ├── cache/      (Redis client)
    └── config/     (App config, wire-up, Swagger, RabbitMQ bindings)
cmd/
└── api/
    └── main.go     (Entry point: config loading, dependency wiring, server start)
```

## 8. Run Instructions
The entire ecosystem must be executable via a single command:
`docker compose up -d`
This will provision PostgreSQL, Redis, RabbitMQ (with Management Plugin UI), Prometheus, Grafana, and the Go application itself.