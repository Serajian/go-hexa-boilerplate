# Workflow

Recipes for the recurring changes in this codebase. Each recipe lists every file it
touches; the rules behind them are in [CONVENTION.md](CONVENTION.md).

- [A. Start a new project from this boilerplate](#a-start-a-new-project-from-this-boilerplate)
- [B. Add a domain](#b-add-a-domain)
- [C. Add an endpoint to an existing domain](#c-add-an-endpoint-to-an-existing-domain)
- [D. Add a migration](#d-add-a-migration)
- [E. Add a config value](#e-add-a-config-value)
- [F. Add a Kafka topic or consumer](#f-add-a-kafka-topic-or-consumer)
- [G. Add a technology](#g-add-a-technology)
- [H. Add an API version](#h-add-an-api-version)
- [I. Add a scheduled job](#i-add-a-scheduled-job)
- [Definition of done](#definition-of-done)

---

## A. Start a new project from this boilerplate

### A1. Module name

```bash
go mod edit -module github.com/<org>/<project>
grep -rl '"github.com/Serajian/go-hexa-boilerplate/' --include='*.go' . \
  | xargs sed -i '' 's|"github.com/Serajian/go-hexa-boilerplate/|"github.com/<org>/<project>/|g'
go mod tidy
```

### A2. App name and ports

- `Makefile`: `APP_NAME := <project>`.
- `.env.example` → copy to `.env`; set `APP_NAME`, `APP_PORT`.
- Local stack on other ports: `make docker-up BASE_PORT=<n>`; then set the
  ports in `.env` from `deployment/docker/.env` (`PORT_POSTGRES`, `PORT_REDIS`,
  `PORT_KAFKA`) and the app's port in `deployment/docker/prometheus/prometheus.yml`.

### A3. Database and Redis

- `.env.example` / `.env`: `DATABASE_1_NAME`, user, password, Redis host and port.
- `deployment/docker/docker-compose.yml` names the project and the database
  from `APP_NAME`; the `app` service's environment mirrors `.env.example` with
  in-stack hosts — keep the two in step.

### A4. Kafka

- `.env.example` / `.env`: `MQ_2_GROUP_ID` (e.g. `<project>_group`). The
  consumer reads the topics its handler routes, named by the `MQ_TOPIC_*` keys.

### A5. Swagger and visible names

- `cmd/server/main.go`: `@title`, `@description`; then `make swag`.
- `README.md`, `public/templates/index.html` (`<title>`): replace `boiler` / `BOILER`.

### A6. Sample domains

`game` is the reference implementation, `boilerplate` is the app domain (health,
metrics) and stays under the new app's name. For a new project:

- rename the app domain to the project's name (Go package name: lowercase, no
  `_` or `-`; e.g. `payments`):
  ```bash
  git mv internal/core/domain/boilerplate internal/core/domain/<app>
  for f in internal/adapters/driven/*/boilerplate_*.go internal/adapters/driving/http/system/boilerplate.go; do
    git mv "$f" "${f//boilerplate/<app>}"
  done
  grep -rl --include='*.go' -e 'domain/boilerplate"' -e 'boilerplate\.' -e 'Boilerplate' . \
    | xargs perl -pi -e 's{domain/boilerplate"}{domain/<app>"}; s/^package boilerplate$/package <app>/; s/\bboilerplate\./<app>./g; s/Boilerplate/<App>/g'
  go build ./...
  ```

- keep `game` until the first real domain exists (copy it — recipe B), then delete
  it: `internal/core/domain/game`, `http/v1/api/api_admin_game.go`, `http/v1/dto/dto_game.go`,
  `repository/game_repo.go`, `cache/game_cache.go`, its container fields, its
  wiring in `bootstrap.go`, its routes, and migration `0001_create_game_table`
  (only before the project's first deploy).

### A7. Project documents

- `docs/ROADMAP.md`: replace the example items with the project's.
- `docs/TODO.md`: clear it.
- `CLAUDE.md`: keep the boilerplate's rules; add the project's own below them.

### A8. Sanity check

```bash
cp .env.example .env
make at-first
make docker-up
make format
make build
make run            # in another terminal: curl -s http://localhost:<APP_PORT>/api/readyz
make test-unit
```

---

## B. Add a domain

Example: domain `league`. Copy from `game` and rename; do not invent a new shape.

1. **Core** — `internal/core/domain/league/`
   - `entity.go`: `Entity` with JSON tags and audit fields.
   - `types.go` (if it has enums): value type with `Validate()` and JSON methods.
   - `port.go`: `DrivenRepository` (and `DrivenPublisher` if it publishes) — only
     what the service consumes; no interface for the service (CONVENTION §2).
   - `service.go`: `Service`, `NewService(...)`.
   - `errors.go`: sentinels via `internal/errs`, coded `league.<name>` (`ErrNotFound = errs.NotFound("league.not_found", "league not found")`).
   - `service_test.go`: table tests against fake driven ports.
2. **Migration** — recipe D.
3. **Driven adapter** — `internal/adapters/driven/repository/league_repo.go`
   (and `publisher/league_publisher.go`), ending with the `var _` check.
4. **Use case** — `internal/usecase/<capability>/` (e.g. `leagueadmin`), copied
   from `gameadmin`:
   - `<capability>.go`: `UseCase`, `New(...)`, the unexported interface of the
     `league` service methods it calls, the output type (`League`).
   - one file per action (`create.go`, …) with its input type.
   - `<capability>_test.go`: tests against a spy of the service interface.
5. **Containers**
   - `internal/adapters/driven/container.go`: `League league.DrivenRepository`
     in `Repository` (and in `Publisher` when the domain publishes events).
   - `internal/adapters/driving/container.go`: `LeagueAdmin *leagueadmin.UseCase`.
6. **Bootstrap** — `internal/bootstrap/bootstrap.go`: build the repository in
   `initDrivenRepositoryAdapters`; the service and the use case in `initUseCases`.
7. **HTTP**
   - `internal/adapters/driving/http/v1/dto/dto_league.go`.
   - `internal/adapters/driving/http/v1/api/api_<audience>_league.go`: its own
     unexported interface for the use case methods it calls, DTO ↔ use case type
     mapping, Swagger annotations. No import of `internal/core`.
   - `internal/adapters/driving/http/http_handler.go`: register under `/api/v1/...`.
8. `make swag`, then the [definition of done](#definition-of-done).

## C. Add an endpoint to an existing domain

1. Domain: a method on the domain's `Service` (and on `DrivenRepository` in
   `port.go` if storage changes); test first in `service_test.go`.
2. Repository method in the driven adapter.
3. Use case: an action method (and input type) in the capability's package, the
   new service method added to its service interface; test first.
4. DTOs in `v<n>/dto/dto_<resource>.go`.
5. Handler: the new method on the handler's use case interface; handler method
   answering through `httpres`, Swagger annotations; route in its `RegisterRoutes`.
6. `make swag`, then the definition of done.

### C2. A list endpoint (paginated)

1. Domain: `List(ctx, page.Request) (page.Result[*Entity], error)` — or, for an
   endless feed, `ListAfter(ctx, page.CursorRequest) (page.CursorResult[*Entity], error)` —
   on `DrivenRepository` and the service; the service passes `req.Normalize()`.
   A cursor list adds `ErrInvalidCursor` to `errors.go`.
2. Repository: by number, `sqlscan.Page(ctx, db, countQuery, query, req.Size,
   req.Offset(), scan<Entity>, args...)`; by cursor, decode `req.After` into an
   unexported cursor struct (the sort key), call `sqlscan.After`, and encode the
   last row's key as `Next` when there are more rows. Queries carry a stable
   `ORDER BY` and no `LIMIT` (CONVENTION §6).
3. Use case and handler as in C: `GET /<resource>` reads the page number and
   size with `httpreq.Page` and answers a `dto.Page[T]` (items and `total`);
   `GET /<resource>/feed` reads the cursor and size with `httpreq.Cursor` and
   answers a `dto.Feed[T]` (items and `next`). `dto.All` converts the items.

## D. Add a migration

1. Next number in `migrations/`:
   `<NNNN>_<verb>_<object>.up.sql`. Migrations are forward-only: a change is
   undone by a new migration, not a `.down.sql`.
2. Plural snake_case table, `i_at` / `u_at` / `d_at` for audited tables, times
   as `TIMESTAMPTZ`, ids as `BIGINT GENERATED ALWAYS AS IDENTITY`, strings as
   `TEXT`, a unique rule as a partial unique index `WHERE d_at IS NULL`; the
   domain's own enum types in the same migration, and a `BEFORE UPDATE`
   trigger calling `update_u_at_column()` (from `0000`).
3. `make run` against the local stack: the app applies pending migrations at
   start-up.
4. Never edit a merged migration; write a new one.

## E. Add a config value

From the environment:

1. Constant in `internal/config/env.go`: `env<Area><Name> string = "<AREA>_<NAME>"`.
2. Field in `internal/config/cfg_<area>.go`, read in `init<Area>Config(e)` with
   `e.str`/`e.int`/`e.bool`/`e.list`; a rule across keys or stages goes in
   `validate`. Add a case to `config_test.go`.
3. Pass it from `bootstrap` to the constructor that uses it (`cfg.<Area>.<Field>`);
   the user never imports `internal/config` to read it.
4. The same key with an example value in `.env.example`.

Fixed in code: a constant in `const.go` of the package that uses it — never in
`internal/config`.

## F. Add a Kafka topic or consumer

1. **Name and contract, once:**
   - config: one key per topic, named after its event (`MQ_TOPIC_GAME_CREATED`,
     default `game.created`), read in `internal/config/cfg_mq.go` into its
     domain's group of `TopicsConfig` (`Topics.Game.Created`), listed in `.env.example` and the compose `app` service;
     bootstrap passes it to the publisher and the consumer, never a constant;
   - contract: a channel in `docs/asyncapi.yaml` with its message schema — what
     a consumer here or in another service reads to learn the topic.
2. Producing — `game.created` is the worked example:
   - port: a `DrivenEventPublisher` method per business event on the domain's
     `port.go` (`GameCreated(ctx, *Entity) error`), called by the service after
     the change is stored;
   - adapter: `internal/adapters/driven/publisher/<domain>_publisher.go` takes
     its domain's topics as one struct, `GameTopics{Created}`, the mirror of
     config's `TopicsConfig.Game`; bootstrap converts the whole group
     (`publisher.GameTopics(cfg.Topics.Game)`), so a new event adds a field to
     both structs, never a constructor argument — and holds an unexported
     event struct that
     matches the AsyncAPI schema: the whole entity (a fact event), fields only
     ever added; it marshals JSON and keys the message by the entity id, so one
     entity's events stay in order;
   - the store and the publish are two steps, not one transaction: a failed
     publish is logged and the event is lost. When consumers must never miss
     one, write the event to an outbox table in the same transaction and let a
     job publish it.
3. Consuming — the example reads `game.created` back:
   - use case: a capability that reacts to the event
     (`internal/usecase/gameevents`, `OnCreated(ctx, GameCreatedInput)`) and
     calls a domain service method; it must be safe to repeat, since a message
     can arrive twice;
   - message: its type in `internal/adapters/driving/messageconsumer/dto/`
     (`dto.GameMessage`), matching the AsyncAPI schema;
   - handler: in `messageconsumer/event/event_<domain>.go`, a field in the
     domain's topics struct (`GameTopics`, the mirror of `TopicsConfig.Game`,
     converted whole by bootstrap), a line in the handler's `RegisterRoutes`,
     and the function that decodes the message and calls the use case through
     the handler's own interface. A new domain also adds its group to
     `Topics` and one line to `Register` in `consumer_handler.go`. The
     consumer subscribes to the router's `Topics()` by itself;
   - contract: a `receive` operation on the channel in `docs/asyncapi.yaml`,
     and a channel for its dead-letter topic `<topic>.dlt`, which is created
     wherever the topic is, with a longer retention; the replay job and the
     alert already cover it (CONVENTION §5).

## G. Add a technology

A database, cache, queue, external API, limiter — anything new. Example: an
`object store` used by `game`.

1. **Infrastructure** — `internal/infrastructure/<tech>/`: the client; env values
   in `internal/config/cfg_<tech>.go`, fixed values in `<tech>/const.go`; its
   lifecycle in `internal/infrastructure/registry/registry_<tech>.go`. Export
   concrete types; declare no interface beside them (CONVENTION §2).
2. **Port** — in the domain's `port.go`, named for what the domain needs, not for
   the technology (`DrivenFileStore`, not `DrivenS3`).
3. **Driven adapter** — `internal/adapters/driven/<kind>/<domain>_<kind>.go`,
   receiving the registry, ending with the `var _` check; a field in
   `internal/adapters/driven/container.go`.
4. **Service and use case** — the service takes the port in `NewService`; the use
   case calls the service (recipe C for a new action).
5. **Driving** — the handler or middleware declares its own interface for the use
   case method and gets the use case from the driving container.
6. **Bootstrap** — build the registry, the driven adapter, then pass it to the
   service in `initUseCases`.

## G2. Add a metric

1. **Port** — the method in the domain's `DrivenMetricCollector` (`port.go`),
   named for what is counted (`OrderPlaced(channel string)`), not for Prometheus.
2. **Service and use case** — a service method calls it; a use case calls the
   service where the event happens.
3. **Collector** — `internal/adapters/driven/collector/<domain>_collector.go`
   defines the metric in its constructor (`r.MustCounter("app_orders_placed_total",
   ..., "channel")`), keeps it as a field and implements the port method; a test
   scrapes the registry's `Handler()` and checks the line.
4. **Bootstrap** — pass `app.metrics` to the collector and the collector to the
   service.

## G2b. Log

- **A failure returned as an error**: return `ErrInternal.Wrap(err)` and log
  nothing — `middleware.FailureLog` logs every 5xx once, with its cause.
- **A failure that is not returned** (a background step, a best-effort write): the
  client or adapter takes `*logger.Logger` in its constructor (bootstrap passes
  `app.log`) and logs it where it happens.
- **A business event** of a domain: add `DrivenLogger` (`Info`, `Error`) to its
  `port.go`, take it in `NewService`, log from the service; add
  `var _ <domain>.DrivenLogger = (*Logger)(nil)` to
  `internal/adapters/driven/logging/logger.go`; bootstrap passes
  `logging.New(app.log)`. Test it with a spy that records the messages.
- Driving adapters and use cases never log.

## G3. Authenticate requests with JWT

`internal/infrastructure/jwt` signs and verifies tokens (`Signer.Sign`,
`Signer.Verify`); nothing uses it yet. To authenticate requests:

1. **Port** — in the domain that owns identity, `port.go`:
   `DrivenTokenIssuer { Issue(ctx, userID string) (string, error); Verify(ctx, token string) (userID string, err error) }`,
   and its errors (`ErrUnauthenticated`, `errs.Unauthorized(...)`) in `errors.go`.
2. **Driven adapter** — `internal/adapters/driven/token/<domain>_token.go` holds
   the `*jwt.Signer` and maps `jwt.ErrExpired` and `jwt.ErrInvalidToken` to the
   domain's errors.
3. **Service and use case** — the service issues a token on login and verifies one
   on `Authenticate`; a use case `auth` returns its own `Principal` type.
4. **Middleware** — `middleware/auth_middleware.go` takes the token from
   `Authorization: Bearer <token>`, calls the use case, stores the principal with
   `reqctx.SetUser`, and answers `httpres.Err` on failure. Handlers read
   `reqctx.User(ctx)` and pass the user id in the use case's input (CONVENTION §5).
5. **Bootstrap** — `jwt.New(cfg.JWT)` (it fails on an unsafe config, so the app does not
   start), then the adapter, then the service.
6. A new claim is a field in `jwt.Claims` and its wire form, with a test.

## G4. Cache a repository read

The cache is a layer between the service and the repository; `cache/game_cache.go`
is the example.

1. `internal/adapters/driven/cache/<domain>_cache.go`: `<Domain>Cache` holds
   `next <d>.DrivenRepository` and `cache *cacher.Cache` (from
   `CacheRegistry.Cache()`), and implements every method of the port, ending with
   the `var _` check.
2. The read: `cacher.Read(ctx, c.cache, key, cacher.<Tier>TTL, func() (*<d>.Entity, error) { … })`,
   the function asking `c.next`. Key: `CACHE:<domain>:<query>:<id>`.
3. A write: ask `c.next`, then `c.cache.Invalidate(ctx, key)` — every instance
   drops the key (bootstrap already runs the listener). Any other method only asks
   `c.next`.
4. An edit must not start from the cache: give the port a `ReadForEdit`, which the
   cache passes on to `c.next`, and have the service's `EditByID` call it.
5. Bootstrap, in `initDrivenRepositoryAdapters`: put the repository into the cache,
   and the cache into the container. Nothing else changes.

## H. Add an API version

When a change would break existing clients (a removed or renamed field, a new
required field, a changed meaning):

1. `cp -r internal/adapters/driving/http/v1 internal/adapters/driving/http/v2`
   and fix the import paths inside `v2/` (`/v1/dto` → `/v2/dto`).
2. Change in `v2/` only what breaks; `v1/` is not touched.
3. `http_handler.go`: import the two versions as `apiv1` and `apiv2`, add
   `registerV2Routes` under `/api/v2`, with the same middleware as v1.
4. Swagger `@Router` paths of `v2` handlers start with `/v2/`; `make swag`.
5. Remove `v1/` only when no client calls it.

## I. Add a scheduled job

1. The work is a use case action (recipe C if it does not exist yet).
2. `internal/adapters/driving/jobs/jobs.go`:
   - add the use case method to an interface of the package (or a new one),
     and the use case to `Jobs` and `New`;
   - a method `func (j *Jobs) <name>(ctx context.Context) error` that calls it;
   - register it in `Register` with `r.Every`, `r.DailyAt`, `r.WeeklyAt` or
     `r.Cron`; add the engine method to `registrar` if it is new to the package.
3. Test in `jobs_test.go` with the spy registrar and a spy of the use case.
4. `bootstrap.go`: pass the use case to `jobs.New`.

## J. Call an external HTTP service

1. **Config** (recipe E): the service's base URL — and its key, if any — in
   `internal/config/cfg_<service>.go`, with the keys in `.env.example`.
2. **Port**: in the domain that needs the call, `port.go`:
   `type Driven<Service> interface { ... }` in the domain's own terms, and the
   errors it may return in `errors.go` (`ErrUnavailable`, …).
3. **Gateway**: `internal/adapters/driven/gateway/<service>_gateway.go` holds a
   `*httpclient.Client`; each method calls `Do`, maps the status to the domain's
   errors and decodes the body into an unexported struct before building the
   entity (CONVENTION §6). It ends with
   `var _ <domain>.Driven<Service> = (*<Service>Gateway)(nil)`.
4. **Test** the gateway against `httptest.NewTLSServer`, including the replies
   that go wrong: error statuses, a broken body, a slow server.
5. **Wiring**: a `Gateway` struct in `driven/container.go`; in `bootstrap.go`
   build `httpclient.New(cfg.BaseURL, headers)`, then the gateway, and pass it to
   the domain service.

---

## Definition of done

- `make check` (format, `go.mod`, build, lint, unit tests — the pre-commit hook
  runs it)
- `make swag` was run when handler annotations changed, and the result committed
- `.env.example`, `ARCHITECTURE.md`, `CONVENTION.md` and this file still describe
  the code
