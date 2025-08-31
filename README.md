# Boiler Project – Hexagonal Architecture 🛠️

این پروژه با معماری **Hexagonal (Ports & Adapters)** طراحی شده تا:
- Domain مستقل از تکنولوژی و فریم‌ورک‌ها باشه.
- زیرساخت‌ها (DB, MQ, HTTP, …) به راحتی قابل جایگزینی باشن.
- تست‌پذیری بالا باشه (mock کردن Ports).
- ساختار تمیز و قابل نگهداری برای پروژه‌های بلندمدت داشته باشیم.

---

## 📂 ساختار دایرکتوری‌ها

```
project/
│
├── cmd/boiler/main.go # Entry point (composition root)
│
├── internal/
│ ├── core/ # Domain layer (pure business logic)
│ │ ├── entities/ # Domain Entities (User, Order, ...)
│ │ ├── services/ # Domain Services (OrderService, ...)
│ │ └── valueobjects/ # Value Objects (Email, OrderID, ...)
│ │
│ ├── ports/ # Ports (interfaces)
│ │ ├── order_repository.go
│ │ └── event_publisher.go
│ │
│ ├── usecase/ # Application layer (use cases)
│ │ └── place_order.go
│ │
│ └── adapters/ # Adapters (implement ports)
│ ├── db/ # Database adapters
│ │ └── postgres_order_repository.go
│ ├── mq/ # Message queue adapters
│ │ └── kafka_publisher.go
│ └── http/ # HTTP entrypoints
│ └── order_handler.go
│
├── infrastructure/
│ ├── registry/ # Dependency wiring
│ │ └── registry.go
│ ├── db/ # DB connection utils
│ └── mq/ # MQ connection utils
│
├── pkg/ # Shared utils (logger, config, ...)
│
└── go.mod

```

---

## 🧩 معماری Hexagonal

```mermaid
flowchart TD

    subgraph Core [Core Domain Layer]
        Entities[Entities\n(User, Order, ...)]
        ValueObjects[Value Objects\n(Email, OrderID, ...)]
        DomainServices[Domain Services\n(OrderService)]
    end

    subgraph Application [UseCase Layer]
        UseCase[UseCases\n(PlaceOrder, CancelOrder, ...)]
    end

    subgraph Ports [Ports (Interfaces)]
        RepoPort[OrderRepository interface]
        PublisherPort[EventPublisher interface]
    end

    subgraph Adapters [Adapters (Implementations)]
        PostgresRepo[PostgresOrderRepository]
        RedisRepo[RedisCacheRepository]
        KafkaPublisher[KafkaEventPublisher]
        HttpHandler[HTTP Handler]
    end

    subgraph Infrastructure [Infrastructure]
        Registry[Registry / Dependency Wiring]
        DB[(Postgres DB)]
        MQ[(Kafka Broker)]
    end

    %% Connections
    HttpHandler --> UseCase
    UseCase --> Entities
    UseCase --> DomainServices
    UseCase --> RepoPort
    UseCase --> PublisherPort
    RepoPort <..> PostgresRepo
    RepoPort <..> RedisRepo
    PublisherPort <..> KafkaPublisher
    PostgresRepo --> DB
    RedisRepo --> DB
    KafkaPublisher --> MQ
    Registry --> UseCase
```

🔄 جریان درخواست (Request Flow)

مثال: ثبت سفارش (POST /orders)

```mermaid
sequenceDiagram
    participant User as Client (User)
    participant HTTP as HTTP Handler (Adapter)
    participant UC as UseCase: PlaceOrder
    participant DS as Domain Service: OrderService
    participant Repo as Port: OrderRepository
    participant Pub as Port: EventPublisher
    participant PSQL as Adapter: PostgresOrderRepository
    participant KAFKA as Adapter: KafkaPublisher
    participant DB as Postgres DB
    participant MQ as Kafka Broker

    User->>HTTP: POST /orders {userID, productID}
    HTTP->>UC: PlaceOrder.Execute(userID, productID)
    UC->>DS: CreateOrder(userID, productID)
    DS-->>UC: New Order Entity
    UC->>Repo: Save(order)
    Repo->>PSQL: Save(order)
    PSQL->>DB: INSERT INTO orders...
    DB-->>PSQL: OK
    UC->>Pub: Publish("orders", order)
    Pub->>KAFKA: Write message
    KAFKA->>MQ: send event
    MQ-->>KAFKA: ack
    UC-->>HTTP: success
    HTTP-->>User: 201 Created
```
### 📌 Driving vs Driven Adapters
````mermaid
flowchart TD

    subgraph User [External User / System]
        U1[Client: Browser / Mobile]
        U2[External Service]
    end

    subgraph Driving [Driving Adapters]
        HTTP[HTTP HandlerREST/gRPC]
        CLI[CLI Command]
        Consumer[Kafka Consumer]
    end

    subgraph Core [Core Application]
        UseCase[UseCase: PlaceOrder]
        Entities[Domain EntitiesOrder, User, ...]
        DomainServices[Domain ServicesOrderService]
        Ports[Ports Interfaces]
    end

    subgraph Driven [Driven Adapters ]
        PostgresRepo[Postgres Repository]
        RedisCache[Redis Cache Adapter]
        KafkaPub[Kafka Publisher]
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
    Ports <-->PostgresRepo
    Ports <--> RedisCache
    Ports <--> KafkaPub

    PostgresRepo --> DB
    RedisCache --> Cache
    KafkaPub --> MQ
````