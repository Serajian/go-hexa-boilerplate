# Boiler Project – Hexagonal Architecture 🛠️

### This project is designed with **Hexagonal Architecture (Ports & Adapters)** in order to: 

- 🧩 Keep the Domain independent from frameworks and infrastructure.
- 🔌 Allow infrastructure components (DB, MQ, HTTP, …) to be easily replaceable.
- 🧪 Ensure high testability (mocking Ports).
- 🏗️ Provide a clean, maintainable structure for long-term projects.

---

## 📂 Directory Structure

```
project/
│
├── main.go                  # Entry point (composition root)
├── bootstrap/               # Application bootstrap (logger, config, ...)
│   └── bootstrap.go
│
├── internal/                # Business logic (Hexagonal Core)
│   ├── core/                # Domain Layer
│   │   ├── entities/        # Entities (Order, User, ...)
│   │   ├── services/        # Domain Services (OrderService, ...)
│   │   └── valueobjects/    # Value Objects (Email, OrderID, ...)
│   │
│   ├── ports/               # Ports (Interfaces)
│   │   ├── order_repository.go
│   │   └── event_publisher.go
│   │
│   ├── usecase/             # Application Layer (UseCases)
│   │   └── place_order.go
│   │
│   └── adapters/            # Adapters (Implementations)
│       ├── driving/         # Driving Adapters (inputs)
│       │   ├── http/        # HTTP / gRPC handlers
│       │   └── cli/         # CLI Commands (e.g. migrate)
│       │
│       └── driven/          # Driven Adapters (outputs)
│           ├── db/          # Database (Postgres, Redis, ...)
│           ├── mq/          # Message Queue (Kafka, ...)
│           └── cache/       # Cache (Redis)
│
├── infrastructure/          # Wiring / Infra connections
│   ├── registry/            # Dependency Injection
│   ├── db/                  # DB connection + migrations
│   ├── mq/                  # MQ connection (Kafka, ...)
│   └── metrics/             # Prometheus / Grafana
│
└── pkg/                     # Shared utils (logger, errors, scheduler, ...)

```

---

## 🧩 Hexagonal Architecture Overview

```mermaid
flowchart TD

    subgraph Core [Core Domain Layer]
        Entities["Entities\n(User, Order, ...)"]
        ValueObjects["Value Objects\n(Email, OrderID, ...)"]
        DomainServices["Domain Services\n(OrderService)"]
    end

    subgraph Application [Application Layer]
        UseCase["UseCases\n(PlaceOrder, CancelOrder, ...)"]
    end

subgraph Ports [Ports :Interfaces]
RepoPort["OrderRepository"]
PublisherPort["EventPublisher"]
end

subgraph Adapters [Adapters]
PostgresRepo["PostgresOrderRepository"]
RedisRepo["RedisCacheRepository"]
KafkaPublisher["KafkaEventPublisher"]
HttpHandler["HTTP Handler"]
end

subgraph Infrastructure [Infrastructure]
Registry["Registry / Wiring"]
DB[(Postgres DB)]
MQ[(Kafka Broker)]
end

%% Flow
HttpHandler --> UseCase
UseCase --> Entities
UseCase --> DomainServices
UseCase --> RepoPort
UseCase --> PublisherPort
RepoPort -.-> PostgresRepo
RepoPort -.-> RedisRepo
PublisherPort -.-> KafkaPublisher
PostgresRepo --> DB
RedisRepo --> DB
KafkaPublisher --> MQ
Registry --> UseCase
```
### 🚦 Driving vs Driven Adapters
````mermaid
flowchart TD

    subgraph User [External User / System]
        U1["Client: Browser / Mobile"]
        U2["External Service"]
    end

subgraph Driving [Driving Adapters :Input]
HTTP["HTTP Handler (REST/gRPC)"]
CLI["CLI Command"]
Consumer["Kafka Consumer"]
end

subgraph Core [Core Application]
UseCase["UseCase: PlaceOrder"]
Entities["Entities (Order, User, ...)"]
DomainServices["Domain Services (OrderService)"]
Ports["Ports (Interfaces)"]
end

subgraph Driven [Driven Adapters :Output]
PostgresRepo["Postgres Repository"]
RedisCache["Redis Cache"]
KafkaPub["Kafka Publisher"]
end

DB[(Postgres DB)]
Cache[(Redis)]
MQ[(Kafka Broker)]

%% Flow
U1 --> HTTP --> UseCase
U2 --> Consumer --> UseCase
CLI --> UseCase

UseCase --> Entities
UseCase --> DomainServices
UseCase --> Ports
Ports -.-> PostgresRepo
Ports -.-> RedisCache
Ports -.-> KafkaPub

PostgresRepo --> DB
RedisCache --> Cache
KafkaPub --> MQ

````

###  🔄 UseCase Flow: PlaceOrder
````mermaid
sequenceDiagram
    participant User as Client (User)
    participant HTTP as HTTP Handler (Driving Adapter)
    participant UC as UseCase: PlaceOrder
    participant DS as Domain Service: OrderService
    participant Repo as Port: OrderRepository
    participant RepoImpl as Adapter: PostgresOrderRepository
    participant DB as Postgres DB
    participant Pub as Port: EventPublisher
    participant PubImpl as Adapter: KafkaPublisher
    participant MQ as Kafka Broker

    User->>HTTP: (1) POST /orders {userID, productID}
    HTTP->>UC: (2) Execute(userID, productID)
    UC->>DS: (3) CreateOrder(userID, productID)
    DS-->>UC: (4) returns Order entity
    UC->>Repo: (5) Save(order)
    Repo->>RepoImpl: (6) Save(order)
    RepoImpl->>DB: (7) INSERT INTO orders...
    DB-->>RepoImpl: (8) OK
    UC->>Pub: (9) Publish(order)
    Pub->>PubImpl: (10) Publish(order)
    PubImpl->>MQ: (11) send event
    MQ-->>PubImpl: (12) ack
    UC-->>HTTP: (13) success
    HTTP-->>User: (14) 201 Created

````

- Driving Adapters = ورودی‌ها (HTTP, CLI, gRPC, Kafka Consumer) → Core رو صدا می‌زنن.
- they call CORE. like: http,cli,grpc,...
- Driven Adapters = خروجی‌ها (DB, MQ, Cache) → توسط Core صدا زده می‌شن.
- they called by CORE. like: DB,mq,...

---

## Migration Driver

````mermaid
sequenceDiagram
    participant App as Go App
    participant Migrate as Migrate Tool
    participant DB as Database
    participant Files as Migration Files

    App->>Migrate: m.Up()
    Migrate->>DB: Check schema_migrations (current version)
    alt DB empty
        Migrate->>Files: Read 0001_*.up.sql
        Files-->>Migrate: SQL
        Migrate->>DB: Apply migration
        DB-->>Migrate: OK
        Migrate->>Files: Read 0002_*.up.sql
        Files-->>Migrate: SQL
        Migrate->>DB: Apply migration
        DB-->>Migrate: OK
        Migrate->>DB: Update schema_migrations → version=2
    end
    App->>Migrate: m.Steps(-1)
    Migrate->>DB: Current version=2
    Migrate->>Files: Read 0002_*.down.sql
    Files-->>Migrate: SQL
    Migrate->>DB: Apply rollback
    DB-->>Migrate: OK
    Migrate->>DB: Update schema_migrations → version=1

    App->>Migrate: m.Down()
    loop Until version=0
        Migrate->>Files: Read latest NNNN_*.down.sql
        Files-->>Migrate: SQL
        Migrate->>DB: Drop / rollback changes
        DB-->>Migrate: OK
        Migrate->>DB: Decrease version
    end

````
---
# 🌐 Flow: Bootstrap → Registry → HTTP Server → Gin Router

````mermaid
flowchart TD

    subgraph Bootstrap [bootstrap.Initialize]
        B1["Create GinAdapter (router)"]
        B2["NewHTTPServerRegistry(handler=gin.Engine)"]
    end

    subgraph Registry [infrastructure/registry/http.go]
        R1["NewHTTPServerRegistry(handler)"]
        R2["Create & store httpserver.ServerHTTP"]
        R3["Hold reference to handler (gin.Engine)"]
    end

    subgraph HTTPServer [infrastructure/httpserver/http_server.go]
        S1["ServerHTTP.Start(ctx, handler)"]
        S2["http.Server{Handler: gin.Engine}"]
        S3["ListenAndServe()"]
        S4["Stop(ctx): Graceful Shutdown"]
    end

    subgraph Router [internal/adapters/driving/http/router.go]
        G1["GinAdapter.New()"]
        G2["Setup Gin engine + swagger + routes"]
    end

    subgraph API [internal/adapters/driving/http/api]
        A1["BoilerAPIHandler.RegisterRoutes()"]
        A2["WebAPIHandler.RegisterRoutes()"]
    end

    B1 --> G1 --> G2 --> A1 & A2
    B2 --> R1 --> R2 & R3
    R1 --> S1
    S1 --> S2 --> S3
    S4 --> R1
````
---
# 🚀 Development Guide

This project uses **Makefile** to simplify development tasks.  
Make sure you have Go installed and `$GOPATH/bin` (or `$HOME/go/bin`) added to your `PATH`.

---

## ⚙️ 1. Setup Development Environment

First, install all required dev tools (formatter, linters, etc.):

```bash
make setup-dev
```
## 🛠️ 2. Common Commands
🔹 Code Quality

- make format → Format and clean up the code (goimports, gofmt, gofumpt, golines, ineffassign, misspell)

- make lint-fix → Run golangci-lint with auto-fix

- make lint → Run golangci-lint to check for issues

- make test → Run all unit tests

🔹 Build & Run

- make build → Build the Go binary (./bin/app)

- make run → Run the application locally

- make clean → Remove build artifacts

🔹 Database Migrations

- make migrate-up → Apply all database migrations

- make migrate-down → Rollback the last migration

🔹 Docker

- make docker-build → Build Docker image

- make docker-up → Start services with Docker Compose

- make docker-down → Stop services with Docker Compose

#### ✅ With these commands, your development workflow will stay consistent, clean, and automated.

---

# 📄 Add Pre-Commit Hook Section

## 🔒 Git Hooks

This project uses a **pre-commit hook** to enforce code quality before commits.  
It runs `golangci-lint`, `format`, and other checks automatically.

### Setup

Run the following command once to enable project-specific git hooks:

```bash
git config core.hooksPath .githooks
chmod +x .githooks/pre-commit
```

#### What happens on commit?

Every time you run git commit, the following will execute automatically:

- make lint-fix → Autofix lint issues

- make lint → Verify no issues remain

- make format → Format & clean up the code

If any step fails, the commit will be blocked until fixed ✅

#### 🛠️ Developer Workflow with Pre-Commit

Just code as usual.

When you git commit -m "your message", the checks will run.

If all pass → commit succeeds.

If not → fix issues and re-commit.

---

### 📋 Enabled Linters with Examples

| **Linter**     | **What it checks**                                                | **Before (❌)**                                                                 | **After (✅)**                                                                 |
|-----------------|-------------------------------------------------------------------|--------------------------------------------------------------------------------|--------------------------------------------------------------------------------|
| `govet`        | Suspicious constructs (shadowed vars, unreachable code, fmt misuse, etc.) | ```go\nx := 1\nx := 2 // redeclared\n```                                       | ```go\nx := 1\nx = 2 // reassigned\n```                                        |
| `staticcheck`  | Bug detection, stylecheck (exported funcs/types must have comments), deprecated APIs | ```go\n// missing comment\nfunc DoWork() {}\n```                              | ```go\n// DoWork handles background jobs.\nfunc DoWork() {}\n```              |
| `unused`       | Finds unused funcs, vars, consts, struct fields                   | ```go\nvar temp = 5 // never used\n```                                         | ```go\n// removed unused var\n```                                              |
| `errcheck`     | Ensures errors are not ignored                                    | ```go\nio.Copy(dst, src) // error ignored\n```                                | ```go\nif _, err := io.Copy(dst, src); err != nil { log.Fatal(err) }\n```     |
| `gocyclo`      | Flags functions with high cyclomatic complexity                   | ```go\nfunc calc(x int){if x>0{if x>10{if x>20{...}}}}\n```                   | Break into smaller functions for readability & testability.                   |
| `forbidigo`    | Blocks forbidden funcs (e.g., `fmt.Print`)                        | ```go\nfmt.Println(\"debug\")\n```                                             | ```go\nlogger.Info(\"debug\")\n```                                             |
| `ineffassign`  | Detects assignments never used                                    | ```go\nerr := doWork()\nerr = nil // overwrites before check\n```              | ```go\nif err := doWork(); err != nil { return err }\n```                      |
| `prealloc`     | Suggests slice preallocation when len is known                    | ```go\ns := []int{}\nfor i:=0;i<100;i++{s=append(s,i)}\n```                   | ```go\ns := make([]int,0,100)\nfor i:=0;i<100;i++{s=append(s,i)}\n```        |
| `dupl`         | Finds duplicate code blocks                                       | ```go\nif u==\"admin\"{...}\nif u==\"root\"{...}\n```                          | Extract into helper: ```go\ncheckUser(u)\n```                                  |
| `misspell`     | Spelling mistakes in comments/strings                             | ```go\n// Receive data\n```                                                    | ```go\n// Receive data\n```                                                    |
| `goconst`      | Detects repeated literals (strings/numbers) and suggests constants| ```go\nif role==\"admin\"{...}\nif user==\"admin\"{...}\n```                   | ```go\nconst RoleAdmin=\"admin\"\nif role==RoleAdmin{...}\n```                 |

### Run linters
```bash
make lint