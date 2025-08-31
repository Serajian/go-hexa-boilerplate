//TODO:1: change name boiler to yours

1) go.mod
2) config.yaml
3) main.go
4) docker-compose.yml (every container name,...) 





for log: localhost:3000-> Configuration → Data Sources->New Data Source → Loki-> url:http://loki:3100
->explore->logs



project/
│
├── cmd/                         # entrypoints (main.go برای سرویس‌ها)
│   └── boiler/
│       └── main.go
│
├── internal/                    # بخش اصلی اپ (private برای پروژه)
│   ├── core/                    # Core domain (منطق اصلی)
│   │   ├── entities/            # موجودیت‌ها (User, Order, Ad, ...)
│   │   ├── services/            # منطق تجاری (use cases)
│   │   └── valueobjects/        # مقادیر خاص (Email, Money, ...)
│   │
│   ├── ports/                   # تعریف interface ها (Ports)
│   │   ├── db_port.go           # interface برای DB
│   │   ├── mq_port.go           # interface برای Message Queue
│   │   └── http_port.go         # interface برای API
│   │
│   ├── adapters/                # Adapters (پیاده‌سازی Ports)
│   │   ├── db/                  # دیتابیس
│   │   │   ├── postgres_adapter.go
│   │   │   └── redis_adapter.go
│   │   ├── mq/                  # پیام‌رسان
│   │   │   └── kafka_adapter.go
│   │   └── http/                # لایه API
│   │       ├── handlers/        # هندلرهای HTTP
│   │       └── middlewares/
│   │
│   └── app/                     # اپلیکیشن (use case orchestrator)
│       └── application_service.go
│
├── pkg/                         # پکیج‌های مشترک (logger, config, ...)
│   ├── logger/
│   └── config/
│
├── deployment/                  # فایل‌های DevOps (docker, k8s, ci)
│   └── docker/
│
└── go.mod
