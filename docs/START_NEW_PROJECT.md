# Start New Project From This Boilerplate

این فایل برای وقتی است که از این repo به عنوان template استفاده می‌کنی و می‌خواهی سریع پروژه جدید را آماده کنی.

## 1) نام Go module را تغییر بده (ضروری)

فایل:

- `go.mod`

کار:

1. مقدار `module boilerplate` را با module جدید جایگزین کن.
2. تمام importهایی که با `github.com/Serajian/go-hexa-boilerplate/...` شروع می‌شوند را به module جدید (`<your-module>/...`) تغییر بده.

نمونه دستور (macOS):

```bash
go mod edit -module github.com/your-org/payments
rg -l '"github.com/Serajian/go-hexa-boilerplate/' | xargs sed -i '' 's|"github.com/Serajian/go-hexa-boilerplate/|"github.com/your-org/payments/|g'
go mod tidy
```

---

## 2) نام اپ و پورت‌ها را تنظیم کن

فایل‌ها:

- `Makefile`
- `.env.example`
- (در پروژه جدید) `.env`

کار:

1. در `Makefile` مقدار `APP_NAME := ...` را روی اسم پروژه جدید بگذار.
2. در `.env` و `.env.example`، `APP_NAME` و `APP_PORT` را تنظیم کن.
3. اگر docker local stack استفاده می‌کنی، `BASE_PORT` را با `make docker-up BASE_PORT=...` ست کن.

---

## 3) تنظیمات دیتابیس و Redis را پروژه‌ای کن

فایل‌ها:

- `.env.example`
- `.env`
- `deployment/docker/docker-compose.yml`

کار:

1. `DATABASE_1_NAME` را از نام پیش‌فرض به نام DB جدید تغییر بده.
2. در صورت نیاز user/password دیتابیس را تغییر بده.
3. Redis host/port را با محیط خودت هماهنگ کن.

نکته:

- `docker-compose.yml` از `APP_NAME` برای naming استفاده می‌کند؛ با تنظیم درست `APP_NAME` بخش زیادی خودکار درست می‌شود.

---

## 4) Kafka group/topic را حتما تغییر بده

فایل‌ها:

- `.env.example` (`MQ_2_GROUP_ID`, `MQ_2_TOPICS`)
- `.env`
- `config/cfg_mq.go`

کار:

1. `MQ_2_GROUP_ID` را پروژه‌ای کن (مثال: `payments_group`).
2. `MQ_2_TOPICS` را با topicهای پروژه جدید تنظیم کن.
3. در `config/cfg_mq.go` مقدار hardcoded فعلی (`kharazmi`) را حذف و پروژه‌ای کن.

---

## 5) Swagger/API metadata را به نام پروژه جدید تغییر بده

فایل‌ها:

- `main.go` (کامنت‌های Swagger)
- `docs/swagger.yaml`
- `docs/swagger.json`
- `docs/docs.go`

کار:

1. در `main.go`، `@title` و `@description` را با نام پروژه جدید تغییر بده.
2. سپس Swagger را regenerate کن:

```bash
make swag
```

---

## 6) ENV key mismatch را اصلاح کن (مهم)

فایل‌ها:

- `config/env.go`
- `.env.example`

وضعیت فعلی:

- کد: `APP_SECRET_SALT_KEY`
- env example: `APP_SECRET_SALT`

کار:

- یکی را به عنوان استاندارد انتخاب کن و هر دو را یکسان کن.

---

## 7) متن‌ها و placeholderهای ظاهری را تمیز کن

فایل‌ها:

- `README.md`
- `public/templates/index.html`
- `deployment/docker/docker-compose.yml` (کامنت‌ها)

کار:

1. اسم پروژه، مثال‌ها و توضیحات `boiler`/`BOILER` را با پروژه جدید جایگزین کن.
2. عنوان HTML (`<title>`) را پروژه‌ای کن.

---

## 8) (اختیاری ولی توصیه‌شده) دامنه نمونه را با دامنه واقعی جایگزین کن

فایل‌ها/پکیج‌های نمونه:

- `internal/core/domain/game`
- `internal/core/domain/hc`
- `internal/adapters/driving/http/api/api_admin_game.go`
- `internal/adapters/driven/repository/game_repo.go`

کار:

1. اگر پروژه جدید domain دیگری دارد، این بخش‌ها را rename یا remove کن.
2. routeها و DTOها را بر اساس domain جدید بازنویسی کن.

---

## 9) sanity check نهایی

به ترتیب اجرا کن:

```bash
cp .env.example .env
make at-first
make docker-up
make format
make build
curl -s http://localhost:<APP_PORT>/api/hc
make test-short
```

اگر این‌ها سبز شد، template برای شروع پروژه جدید آماده است.

---

## سریع‌ترین چک‌لیست

- [ ] `go.mod` و همه importها از `boilerplate` به module جدید تغییر کرد
- [ ] `APP_NAME`, `APP_PORT`, `BASE_PORT` تنظیم شد
- [ ] DB/Redis config پروژه‌ای شد
- [ ] Kafka group/topic پروژه‌ای شد
- [ ] Swagger title/description regenerate شد
- [ ] `APP_SECRET_SALT(_KEY)` یکدست شد
- [ ] README و placeholderها به نام پروژه جدید به‌روزرسانی شد
- [ ] app بالا آمد و `/api/hc` پاسخ داد
