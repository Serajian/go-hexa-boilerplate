![Go Version](https://img.shields.io/badge/Go-1.25%2B-00ADD8?logo=go)
# Boiler Project – Hexagonal Architecture 🛠️

### This project is designed with **Hexagonal Architecture (Ports & Adapters)** in order to: 

- 🧩 Keep the Domain independent from frameworks and infrastructure.
- 🔌 Allow infrastructure components (DB, MQ, HTTP, …) to be easily replaceable.
- 🧪 Ensure high testability (mocking Ports).
- 🏗️ Provide a clean, maintainable structure for long-term projects.

---

## 📑 Table of Contents

- [⚡ Quick Start (Local)](#-quick-start-local)
- [🔐 Required ENV (Minimum)](#-required-env-minimum)
- [📂 Directory Structure](#-directory-structure)
- [🧩 Hexagonal Architecture Overview](#-hexagonal-architecture-overview)
- [Cache (وضعیت فعلی پروژه)](#cache-وضعیت-فعلی-پروژه)
- [🧪 API Quick Check (curl)](#-api-quick-check-curl)
- [Migration Driver](#migration-driver)
- [🚀 Development Guide](#-development-guide)
- [Troubleshooting](#troubleshooting)

---

## ⚡ Quick Start (Local)

1. Create local env file:

```bash
cp .env.example .env
```

2. Start local dependencies (postgres, redis, kafka, ...):

```bash
make docker-up
```

3. Run app:

```bash
go run main.go
```

4. Verify app is up:

```bash
curl -s http://localhost:2010/api/hc
```

5. Open Swagger UI:

`http://localhost:2010/api/swagger/index.html`

---

## 🔐 Required ENV (Minimum)

| Key | Example | Why |
|-----|---------|-----|
| `APP_PORT` | `2010` | HTTP server port |
| `APP_DEBUG` | `false` | Gin mode + debug logging behavior |
| `APP_LOG_LEVEL` | `trace` | log level |
| `DATABASE_1_TYPE` | `postgres` | main SQL database type |
| `DATABASE_1_HOST` | `127.0.0.1` | postgres host |
| `DATABASE_1_PORT` | `1001` | postgres port (local stack) |
| `DATABASE_1_NAME` | `hexag_bp_postgres` | postgres DB name |
| `DATABASE_1_USER` | `admin` | postgres user |
| `DATABASE_1_PASSWORD` | `admin` | postgres password |
| `DATABASE_2_TYPE` | `redis` | secondary DB adapter type |
| `DATABASE_2_HOST` | `127.0.0.1` | redis host |
| `DATABASE_2_PORT` | `1004` | redis port (local stack) |
| `MQ_1_TYPE` | `producer` | kafka producer adapter type |
| `MQ_1_ADDRESS` | `127.0.0.1` | kafka broker host |
| `MQ_1_PORT` | `29092` | kafka broker port |
| `MQ_2_TYPE` | `consumer` | kafka consumer adapter type |
| `MQ_2_GROUP_ID` | `kharazmi_group` | consumer group id |

`Note`: current code reads `APP_SECRET_SALT_KEY`, but `.env.example` defines `APP_SECRET_SALT`.

---

## 📂 Directory Structure

```txt
.
├── Makefile                          # دستورات build/test/lint/run و کارهای تکراری توسعه
├── README.md                         # توضیحات پروژه، نحوه اجرا، معماری، قراردادها
├── main.go                            # entrypoint: load config + bootstrap + start
├── bootstrap                         # بوت‌استرپ و wire کردن dependencyها
│   └── bootstrap.go                  # ساخت container/registryها و آماده‌سازی اجرای اپ
├── config                            # کانفیگ‌ها و ENV parsing
├── deployment                        # فایل‌های دیپلوی/لوکال استک (Docker و observability)
│   └── docker                        # منابع مربوط به docker-compose و سرویس‌های جانبی
│       ├── Dockerfile                # دستور ساخت image اپ
│       ├── docker-compose.yml        # استک لوکال: db/redis/monitoring/...
│       ├── init                      # اسکریپت‌های init برای سرویس‌ها
│       │   └── init.sql              # init/seed دیتابیس برای محیط لوکال
│       ├── prometheus                # کانفیگ Prometheus
│       │   └── prometheus.yml        # scrape targets / rules (اگر تعریف شده)
│       ├── promtail                  # کانفیگ Promtail برای جمع‌آوری لاگ
│       │   └── promtail-config.yml   # ارسال لاگ‌ها به Loki
│       └── volumes                   # داده‌های persist شده سرویس‌های لوکال (runtime data)
├── infrastructure                    # پیاده‌سازی‌های infra و lifecycle management
│   ├── database                      # اتصال دیتابیس‌ها + migrationها
│   │   ├── database_postgres.go      # init/pool/connection برای Postgres
│   │   ├── database_redis.go         # init/client برای Redis
│   │   └── migrations                # فایل‌های migration (schema evolution)
│   │       ├── 0000_create_general.up.sql  # مایگریشن پایه
│   │       └── 0001_create_game_table.up.sql # مایگریشن مربوط به game
│   ├── dependencies.go               # سازنده‌ها/پکیج‌های کمکی برای ساخت dependencyهای infra
│   ├── cache                         # پیاده‌سازی cache engine
│   │   └── ristretto.go              # in-memory cache با policy و cost-based eviction
│   ├── httpserver                    # setup سرور HTTP در سطح infra
│   │   └── http_server.go            # start/stop/graceful server wiring
│   ├── messaging                     # آداپترهای messaging (Kafka)
│   │   ├── kafka_consumer.go         # مصرف پیام‌ها و dispatch به handlerها
│   │   └── kafka_producer.go         # تولید/ارسال پیام‌ها (publish)
│   ├── metrics                       # متریک‌ها و instrumentation (Prometheus و ...)
│   └── registry                      # رجیستری lifecycle منابع (db/cache/http/messaging)
│       ├── registry_cache.go         # مدیریت cache shared در کل اپ
│       ├── registry_db.go            # مدیریت چرخه عمر DBها
│       ├── registry_http.go          # مدیریت چرخه عمر HTTP server
│       └── registry_messaging.go     # مدیریت چرخه عمر consumer/producerها
├── internal                          # هسته hexagonal + آداپترها
│   ├── adapters                      # adapters (driving/driven)
│   │   ├── driven                    # outbound adapters (هسته -> بیرون)
│   │   │   ├── container.go          # ساخت و نگه‌داری outbound adapterها
│   │   │   ├── publisher             # publish eventها به MQ
│   │   │   │   ├── game_publisher.go # publisher دامنه game
│   │   │   │   └── hc_publisher.go   # publisher health-check/heartbeat
│   │   │   └── repository            # persistence adapters (DB/Cache)
│   │   │       ├── game_repo.go      # repo دامنه game
│   │   │       └── hc_repo.go        # repo health-check
│   │   └── driving                   # inbound adapters (بیرون -> هسته)
│   │       ├── container.go          # ساخت و نگه‌داری inbound adapterها
│   │       ├── http                  # HTTP adapter (API + middleware + dto)
│   │       │   ├── api               # handlerها/routeهای API
│   │       │   ├── dto               # DTOهای request/response و mapping
│   │       │   ├── http_handler.go   # setup router و اتصال handlerها
│   │       │   └── middleware        # middlewareها (auth/log/trace/recovery/...)
│   │       └── receiver              # دریافت پیام‌ها به عنوان ورودی سیستم
│   │           └── message_consumer.go # consumer inbound که usecase/service را صدا می‌زند
│   └── core                          # domain core (business logic)
│       ├── domain                    # ماژول‌های دامنه
│       │   ├── game                  # bounded-context: game
│       │   │   ├── entity.go         # entity/aggregateهای game
│       │   │   ├── errors.go         # خطاهای business دامنه game
│       │   │   ├── port.go           # ports/interfaces دامنه game
│       │   │   ├── service.go        # سرویس/یوزکیس‌های game
│       │   │   └── types.go          # type/VO/enums مخصوص game
│       │   ├── hc                    # bounded-context: health-check
│       │   └── user                  # bounded-context: user
│       └── shared                    # مدل‌ها/تایپ‌های مشترک بین دامنه‌ها
│           └── model
├── pkg                               # ابزارهای عمومی/فنی (cross-cutting)
│   ├── auth                          # ابزار auth
│   ├── dbscanner                     # helperهای اسکن نتیجه DB
│   ├── errs                          # error utilities مشترک
│   ├── httpclient                    # wrapper برای http client
│   ├── httpresponse                  # استاندارد responseها
│   ├── logger                        # لاگر مشترک
│   ├── scheduler                     # زمان‌بند jobها
│   ├── stepdebug                     # step-based debugging/tracing
│   ├── traceid                       # تولید و حمل trace_id
│   └── cacheutil                     # helperهای generic برای Get/Set JSON روی cache
├── go.mod                            # تعریف module و dependencyها
├── go.sum                            # checksum dependencyها
├── public                            # assetهای عمومی (static/templates)
│   └── templates
│       └── index.html                # template استاتیک/SSR (اگر استفاده شود)
└── scripts                           # اسکریپت‌های کمکی
    └── gen-ports-env.sh              # تولید env/portها یا helper برای dev/deploy

78 directories, 79 files              # خروجی آماری tree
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
RistrettoRepo["RistrettoCacheRepository"]
KafkaPublisher["KafkaEventPublisher"]
HttpHandler["HTTP Handler"]
end

subgraph Infrastructure [Infrastructure]
Registry["Registry / Wiring"]
DB[(Postgres DB)]
Cache[(Ristretto In-Memory Cache)]
MQ[(Kafka Broker)]
end

%% Flow
HttpHandler --> UseCase
UseCase --> Entities
UseCase --> DomainServices
UseCase --> RepoPort
UseCase --> PublisherPort
RepoPort -.-> PostgresRepo
RepoPort -.-> RistrettoRepo
PublisherPort -.-> KafkaPublisher
PostgresRepo --> DB
RistrettoRepo --> Cache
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
RistrettoCache["Ristretto Cache"]
KafkaPub["Kafka Publisher"]
end

DB[(Postgres DB)]
Cache[(Ristretto In-Memory Cache)]
MQ[(Kafka Broker)]

%% Flow
U1 --> HTTP --> UseCase
U2 --> Consumer --> UseCase
CLI --> UseCase

UseCase --> Entities
UseCase --> DomainServices
UseCase --> Ports
Ports -.-> PostgresRepo
Ports -.-> RistrettoCache
Ports -.-> KafkaPub

PostgresRepo --> DB
RistrettoCache --> Cache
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

## Cache (وضعیت فعلی پروژه)

- Cache اصلی پروژه از نوع **in-memory** و مبتنی بر **Ristretto** است (نه Redis).
- Redis در این پروژه به عنوان Database adapter هم وجود دارد، ولی cache لایه repository فعلا روی `Ristretto` قرار دارد.
- Cache در bootstrap یک‌بار initialize می‌شود و به repositoryها inject می‌شود.

### Cache Config فعلی (Ristretto)

- `NumCounters = 5,000,000`
- `MaxCost = 100MB`
- `BufferItems = 64`
- `TtlTickerDurationInSec = 5`
- `Cost(value) = len(value)` (بر اساس سایز بایت)

### Key Strategy

- الگوی کلید cache:
- `cache:{namespace}:{queryID}:{id}`
- نمونه:
- `cache:game:read_by_id:10`

### JSON Helpers

- فایل: `pkg/cacheutil/json.go`
- `GetJSON[T]`: داده را از cache خوانده و unmarshal می‌کند (اگر JSON خراب باشد، همان کلید حذف می‌شود).
- `SetJSON[T]`: مقدار را JSON کرده و بدون TTL در cache می‌گذارد.
- `SetJSONWithTTL[T]`: مقدار را JSON کرده و با TTL ذخیره می‌کند.

### Current Usage در Repository

- `internal/adapters/driven/repository/game_repo.go`
- متد `ReadByID` ابتدا cache را با namespace=`game` و queryID=`read_by_id` چک می‌کند.
- در cache-miss، از Postgres می‌خواند و نتیجه را دوباره در cache ذخیره می‌کند.

---

## 🧪 API Quick Check (curl)

### Health Check

```bash
curl -s http://localhost:2010/api/hc
```

### Create Game

```bash
curl -X POST http://localhost:2010/api/v1/admin/game/ \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Champions League 2026",
    "default_league_id": 1,
    "start_date": "2026-01-10T00:00:00Z",
    "end_date": "2026-06-10T00:00:00Z",
    "status": "ACTIVE"
  }'
```

### Get Game By ID

```bash
curl -s "http://localhost:2010/api/v1/admin/game/?id=1"
```

### Update Game

```bash
curl -X PATCH http://localhost:2010/api/v1/admin/game/ \
  -H "Content-Type: application/json" \
  -d '{
    "id": 1,
    "name": "Updated Name",
    "default_league_id": 2,
    "start_date": "2026-01-12T00:00:00Z",
    "end_date": "2026-06-12T00:00:00Z",
    "status": "ACTIVE"
  }'
```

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

    subgraph Registry [infrastructure/registry/registry_http.go]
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

    subgraph Router [internal/adapters/driving/http/http_handler.go]
        G1["GinAdapter.New()"]
        G2["Setup Gin engine + swagger + routes"]
    end

    subgraph API [internal/adapters/driving/http/api]
        A1["HCHandler + GameAdminHandler RegisterRoutes()"]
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

you can get help by:
````bash
make help
````
---

## ⚙️ Setup Development Environment

First, install all required dev tools (formatter, linters, etc.):

```bash
make at-first
```

#### 🛠️ Developer Workflow with Pre-Commit

Just code as usual.

When you git commit -m "your message", the checks will run.

If all pass → commit succeeds.

If not → fix issues and re-commit.


---

## 📜 View Logs (Grafana + Loki)

برای دیدن لاگ‌ها:

1. پورت Grafana را از فایل `deployment/docker/.env` چک کن (`PORT_GRAFANA`).
2. Grafana را باز کن: `http://localhost:<PORT_GRAFANA>` (مثال فعلی: `http://localhost:1010`)
3. Login کن با `admin / mypass`
4. از منو برو به: `Configuration` -> `Data Sources` -> `New data source`
5. نوع datasource را انتخاب کن: `Loki`
6. URL را بزن: `http://loki:3100`
7. `Save & test` را بزن
8. برو به `Explore` و تب `Logs` را انتخاب کن

نکته:
- اگر `BASE_PORT=1000` باشد، معمولا `PORT_GRAFANA=1010` و `PORT_LOKI=1011` می‌شود.
- داخل Grafana، URL دیتاسورس Loki همچنان باید `http://loki:3100` باشد.

---

## Troubleshooting

- `docker-up failed`: ensure Docker daemon is running and rerun `make docker-up`.
- `connection refused` on `/api/hc`: check app process (`go run main.go`) and `APP_PORT` in `.env`.
- `swagger page is empty`: regenerate docs with `make swag` and restart app.
- `migrate command not found`: install golang-migrate CLI first.
- `Kafka consumer not receiving`: verify `MQ_2_GROUP_ID`, broker port, and kafka container health.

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
