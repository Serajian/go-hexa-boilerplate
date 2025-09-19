![Go Version](https://img.shields.io/badge/Go-1.25%2B-00ADD8?logo=go)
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
# 📖 Makefile Usage

| Category                 | Command              | Description |
|--------------------------|----------------------|-------------|
| ⚙️ **Development Setup** | `make setup-dev`     | Install development tools (golines, gofumpt, ineffassign, golangci-lint, misspell) |
| 📦 **Dependencies**      | `make deps`          | Download and tidy Go module dependencies (`go mod tidy && go mod download`) |
| 🧹 **Code Quality**      | `make format`        | Format and clean up code (goimports, gofmt, gofumpt, golines, vet, ineffassign, misspell) |
|                          | `make lint`          | Run golangci-lint to check for issues |
|                          | `make lint-fix`      | Run golangci-lint with auto-fix |
|                          | `make autodoc`       | Detect exported funcs/types missing comments |
|                          | `make check-vet`     | Run `go vet` for static analysis |
| 🧪 **Testing**           | `make test`          | Run all unit tests with race detector and coverage |
|                          | `make bench`         | Run benchmarks (`go test -bench=.`) |
| 🔨 **Build & Run**       | `make build`         | Build Go binary into `./build/boilerplate` |
|                          | `make run`           | Run the application locally |
|                          | `make clean`         | Remove build artifacts and coverage file |
| 🗄️ **Database**         | `make migrate-up`    | Apply all database migrations |
|                          | `make migrate-down`  | Roll back the last migration |
| 🐳 **Docker**            | `make docker-build`  | Build Docker image |
|                          | `make docker-up`     | Start services with Docker Compose |
|                          | `make docker-down`   | Stop services with Docker Compose |
|                          | `make del-volumes`   | Stop Docker Compose and remove `volumes` and `init` folders |
|                          | `make reset-docker`  | Reset Docker environment: down → remove volumes/init → up |
| 🧾 **Project Checks**    | `make check`         | Run full checks (deps, setup-dev, format, vet, tests) |
|                          | `make check-lite`    | Run lightweight checks (lint-fix, lint, vet, format) – for pre-commit |
| 🗑️ **clean branches**    | `make clean-branches`| Delete all local branches except master and dev |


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
```
---

# 📌 Gin — Binding + Validation Tags

| Tag Type | Purpose | Example |
|----------|----------|---------|
| `json:"name"` | Read data from JSON body | `Name string json:"name"` |
| `form:"name"` | Read data from POST form (x-www-form-urlencoded) | `Name string form:"name"` |
| `query:"page"` | Read data from query string | `Page int query:"page"` → `/users?page=2` |
| `uri:"id"` | Read data from URI parameter | `ID int uri:"id"` → `/users/:id` |
| `header:"Authorization"` | Read data from HTTP header | `Token string header:"Authorization"` |
| `binding:"required"` | Field must be present (not nil/zero) | `Name string json:"name" binding:"required"` |
| `binding:"omitempty"` | Skip validation if field is empty/zero | `Nickname string json:"nickname" binding:"omitempty"` |
| `binding:"gte=0,lte=10"` | Numeric validation → between 0 and 10 | `Score int json:"score" binding:"gte=0,lte=10"` |
| `binding:"len=11"` | Exact string length | `Phone string json:"phone" binding:"len=11"` |
| `binding:"min=3,max=20"` | String length between 3 and 20 | `Username string json:"username" binding:"min=3,max=20"` |
| `binding:"email"` | Valid email format | `Email string json:"email" binding:"required,email"` |
| `binding:"url"` | Must be a valid URL | `Website string json:"website" binding:"omitempty,url"` |
| `binding:"uuid4"` | Valid UUID v4 | `UUID string json:"uuid" binding:"required,uuid4"` |
| `binding:"oneof=ACTIVE INACTIVE"` | Must be one of listed values | `Status string json:"status" binding:"oneof=ACTIVE INACTIVE"` |
| `binding:"datetime=2006-01-02"` | Must match datetime format | `DOB string json:"dob" binding:"datetime=2006-01-02"` |
| `binding:"ip"` / `ipv4` / `ipv6` | Must be valid IP address | `IP string json:"ip" binding:"ip"` |
| `binding:"dive"` | Apply validation to slice/map elements | `Tags []string json:"tags" binding:"dive,required"` |

---
## 📋 gops Command Summary
| Command              | Description                                          | Practical Use                             |
|----------------------|------------------------------------------------------|-------------------------------------------|
| `gops`               | List all running Go processes (PID, name, Go version) | See which Go services are running          |
| `gops <pid>`         | Show general info about the process (binary, Go version, start time, args) | Quick check of a service’s details |
| `gops stack <pid>`   | Get live goroutine stack trace                        | Debugging deadlocks or stuck goroutines    |
| `gops memstats <pid>`| Show memory & GC stats (heap, allocs, frees, pause time) | Monitor memory and garbage collector   |
| `gops gc <pid>`      | Trigger garbage collection manually                   | Test GC behavior or free memory            |
| `gops ports <pid>`   | Show TCP/UDP ports the process has opened             | Find which port a service is listening on  |
| `gops stats <pid>`   | Display runtime stats (goroutines, threads, uptime, CPU usage) | Live monitoring of a program        |
| `gops signal <pid> <signal>` | Send special signal (`quit`, `stack`, `gc`)   | Get debug info without killing the process |
| `gops help`          | Show full list of commands                           | Quick reference                            |


# 📝 Memory Leak Checklist with `gops memstats <PID>`

| فیلد              | سالم (✅)                                           | مشکوک/Leak (⚠️)                                  | چرا مهمه؟                                 |
|-------------------|-----------------------------------------------------|--------------------------------------------------|-------------------------------------------|
| **alloc / heap-alloc** | مقدار ثابت یا نوسان منطقی (مثلاً ۱۰–۱۰۰MB)         | رشد مداوم بدون کاهش                               | میزان حافظه در حال استفاده روی heap       |
| **total-alloc**   | نزدیک به `alloc` و رشد کند                          | خیلی بیشتر از `alloc` و دائماً در حال افزایش     | نشان می‌دهد حافظه‌ها بعداً آزاد می‌شوند   |
| **heap-objects**  | نوسان بالا/پایین (مثلاً ۵k → ۱۰k → ۶k)             | رشد پیوسته (۵k → ۱۰۰k → ۱M ...)                  | شمار آبجکت‌های زنده روی heap              |
| **num-gc**        | به‌مرور زیاد می‌شود با فاصله منطقی                  | خیلی زیاد (GC بیش‌فعال) یا خیلی کم (GC غیرفعال)  | سلامت چرخه جمع‌آوری زباله (GC)           |
| **gc-pause-total**| پایین (µs یا چند ms)                               | بالا (ms تا s)                                   | وقفه زیاد یعنی فشار GC روی برنامه        |
| **next-gc**       | فاصله منطقی با `heap-alloc` (مثلاً alloc=10MB, next=20MB) | همیشه نزدیک به alloc یا بی‌تغییر                 | زمان‌بندی مناسب اجرای GC                  |
| **sys**           | معمولاً چند برابر alloc ولی نسبتاً ثابت             | رشد مداوم                                        | حافظه‌ای که از OS گرفته شده               |

## تفسیر سریع
- ✅ اگر `alloc` ثابت بماند یا نوسان داشته باشد → سالم
- ⚠️ اگر `alloc` و `heap-objects` فقط بالا بروند و پایین نیایند → احتمال **memory leak**
- ✅ اگر `total-alloc ≈ alloc` → آزادسازی حافظه درست کار می‌کند
- ⚠️ اگر `total-alloc >> alloc` → حافظه‌ها برگشت داده نمی‌شوند
- ✅ `gc-pause-total` کم → GC سالم و سبک
- ⚠️ `gc-pause-total` زیاد → GC می‌تواند latency ایجاد کند
---

