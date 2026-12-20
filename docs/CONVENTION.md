# Conventions

The rules this codebase follows. They describe the code as it is; new code follows
them, and a change that breaks one changes this file in the same commit.

How the parts work together is in [ARCHITECTURE.md](ARCHITECTURE.md); the steps for
adding something are in [WORKFLOW.md](WORKFLOW.md). Every rule below can be seen at
work in the `game` domain: `internal/core/domain/game` and the adapters that serve
it (`git ls-files | grep game`). In a project that began as a copy of the boilerplate,
`game` has become the first domain; where the example is then, WORKFLOW says as it begins.

1. [Layers and the direction of imports](#1-layers-and-the-direction-of-imports)
2. [Interfaces belong to the consumer](#2-interfaces-belong-to-the-consumer)
3. [A domain package](#3-a-domain-package)
4. [Use cases](#4-use-cases--internalusecase)
5. [Driving adapters (inbound)](#5-driving-adapters-inbound)
6. [Driven adapters (outbound)](#6-driven-adapters-outbound)
7. [Wiring](#7-wiring)
8. [Errors](#8-errors)
9. [Configuration](#9-configuration)
10. [Database migrations](#10-database-migrations)
11. [Logging and context](#11-logging-and-context)
12. [Tests](#12-tests)
13. [Formatting and lint](#13-formatting-and-lint)
14. [Commits and branches](#14-commits-and-branches)
15. [Language](#15-language)
16. [File names](#16-file-names)
17. [Keeping the structure as the app grows](#17-keeping-the-structure-as-the-app-grows)

## 1. Layers and the direction of imports

```
driving adapters ──► use cases ──► core domains ◄── driven adapters ──► infrastructure
 (http, jobs,       (internal/      (services,       (repository, publisher,  (postgres, redis,
  messageconsumer)   usecase)        driven ports)    collector, limiter)      kafka, cache, …)
bootstrap wires everything; only cmd imports bootstrap.
```

Logger, trace id and metrics are technologies in `internal/infrastructure`, injected
like any other: into infrastructure clients, driven adapters and bootstrap. Never
into driving adapters, use cases or the core; a service that logs does it through
its own `DrivenLogger` port.

**Every technology follows one path.** Its implementation lives in
`internal/infrastructure/<tech>`; a driven adapter imports it and implements a
domain's driven port with it; the domain service uses the port; a use case calls
the service; a driving adapter calls the use case. Database, cache, producer,
metrics, logger, rate limiter, and any technology added later go this way — even when the
caller is a middleware: a middleware is a driving adapter and calls its own use
case (e.g. `middleware.RateLimit` → `ratelimit` use case → `boilerplate.Admit` →
`limiter.BoilerplateSharedRateLimiter` → `infrastructure/ratelimiter`).
Inbound technologies (HTTP server, Kafka consumer, scheduler) also live in
infrastructure; bootstrap plugs the driving adapter (routes, consumer handler,
jobs) into them.

**Infrastructure builds, configures and owns a technology; an adapter never
imports it.** The HTTP router, the HTML templates and the Swagger UI are built
in `infrastructure/httpserver` (`NewRouter`, `Templates`, `Docs`). The driving
HTTP adapter speaks the standard library only — handlers are
`func(http.ResponseWriter, *http.Request)`, middleware is
`func(http.Handler) http.Handler` — and declares the small interfaces it needs
(`router.Handle(pattern, handler)`, `pages.ExecuteTemplate`), which bootstrap
fills with what infrastructure built. Swapping the router touches
infrastructure only. The Kafka adapter does the same with
`infrastructure/messaging` (`NewRouter`, the consumer): it registers handlers
of plain Go types on `router.Handle(topic, handler)`.

| Package | May import | Must not import |
|---|---|---|
| `cmd/<program>` | `internal/bootstrap` | everything else |
| `internal/core/domain/<d>` | stdlib, `internal/errs`, `internal/core/shared` | `net/http`, `database/sql`, redis, kafka, `config`, `infrastructure`, any adapter, any use case, another domain |
| `internal/core/shared` | stdlib | everything else |
| `internal/usecase/<u>` | core domains (their entities, types and errors; their services through its own interfaces, §2), `internal/core/shared`, stdlib, `internal/errs` | adapters, `config`, `infrastructure`, `net/http`, sql, redis, kafka, another use case |
| `internal/adapters/driving/...` | **use cases only** (for core behaviour), `internal/errs`, `pkg/*` | `internal/core/...`, driven adapters, `internal/infrastructure/...`, `internal/config` (settings come as constructor arguments) |
| `internal/adapters/driven/...` | core ports, entities and errors, `internal/errs`, `internal/infrastructure/registry`, `internal/infrastructure/httpclient`, `internal/infrastructure/database/sqlscan`, `internal/infrastructure/cacher`, `internal/infrastructure/{jwt,password}`, `internal/infrastructure/{logger,metrics,ratelimiter,messaging,traceid}`, `pkg/*` | driving adapters, use cases, `internal/config` |
| `internal/infrastructure/...` | `internal/config` (its types only, received from bootstrap), other infrastructure packages, `pkg/*` | core, use cases, adapters, `internal/errs` |
| `internal/config` | stdlib, third-party | everything in the module |
| `internal/errs` | stdlib | everything else |
| `pkg/...` (made when something needs it) | stdlib, third-party | `internal/...` |
| `internal/bootstrap` | everything | — |

Tests keep the limits of the package they are in. To check the table, paste this in
a shell; **a layer is broken when it prints anything**:

```bash
M=$(go list -m)/internal
imports() { go list -f '{{range .Imports}}{{$.ImportPath}} -> {{.}}{{"\n"}}{{end}}' "./internal/$1/..."; }

imports core             | grep -E -- '-> (net/http|database/sql|[^/]*\.)' | grep -vE -- "-> $M/(errs|core/shared)"
imports usecase          | grep -E -- '-> (net/http|database/sql|[^/]*\.)' | grep -vE -- "-> $M/(errs|core)"
imports adapters/driving | grep -E -- '-> [^/]*\.' | grep -vE -- "-> $M/(errs|usecase|adapters/driving)"
imports adapters/driven  | grep -E -- "-> $M/(config|usecase|adapters/driving)"
imports infrastructure   | grep -E -- "-> $M/(errs|core|usecase|adapters)"
```

## 2. Interfaces belong to the consumer

**An interface is declared in the package that uses it, never in the package that
implements it.** This is the most important rule in the codebase.

- Go interfaces are satisfied implicitly, so the implementer needs no interface to
  point at. The consumer declares exactly the methods it calls — "ask only for what
  you need" (*The Go Programming Language*, ch. 7) — and nothing more.
- **Driven ports are correct where they are.** The service *consumes* a repository,
  a publisher, a collector; so `DrivenRepository`, `DrivenEventPublisher`,
  `DrivenMetricCollector` live in the domain package, next to the service that
  calls them, and the adapters satisfy them.
- **A domain package declares no interface for its own service.** The service is
  the *producer* of that behaviour; an interface beside it (`type Driving
  interface` in `port.go`) is an interface defined by its implementer, and is not
  allowed. A domain package exports the concrete `*Service`.
- The same rule holds at every boundary:
  - a **use case** consumes domain services, so it declares (unexported) the
    interfaces of the services it calls — `gameadmin.gameService`;
  - a **driving adapter** consumes use cases, so each handler or middleware
    declares (unexported) the interface of the use case methods it calls —
    `api.gameAdmin`, `middleware.requestRecorder`. The use case satisfies it;
  - **infrastructure declares no interface for its own clients.** A technology
    package exports concrete types (`*database.Postgres`, `*messaging.KafkaProducer`,
    `*cacher.Cache`) and no `var _` check against an interface. A registry holds
    the concrete types; it declares an interface only where it handles several
    types alike (`registry.store` opens Postgres and Redis the same way). A driven
    adapter that wants a seam declares its own (`publisher.producer`, one method).
- No interface "for later": an interface appears when a consumer needs one, not
  because a type exists.

## 3. A domain package

`internal/core/domain/<name>/`, package name = domain name, singular, lowercase.

**All business logic of a domain lives inside that domain's package, and the
package stands on its own.** Its rules, validations, state transitions and
calculations are never in a handler, a DTO, a repository, a SQL query, middleware
or another domain. Another package may call the domain; it never decides for it.

The files below are the ones most domains share. They are the default home for
code — put it in one of them when it fits:

| File | Holds |
|---|---|
| `entity.go` | `type Entity struct` — the domain object, with JSON tags; audit fields `CAT`, `UAT`, `DAT *time.Time` (`c_at`, `u_at`, `d_at`) when persisted; an unexported `validate()` with the rules every stored entity keeps, called by each service method that creates or changes one |
| `types.go` | value types and enums (`type StatusType string`) with `Validate()` and JSON (un)marshalling that validates |
| `port.go` | only the interfaces the service consumes: `Driven<Kind>` (`DrivenRepository`, `DrivenEventPublisher`, `DrivenLogger`) — see §2 |
| `service.go` | `type Service struct` and `NewService(<driven ports>...) *Service`; no interface for the service itself |
| `errors.go` | the domain's sentinel errors, built with `internal/errs` |

- Not every domain needs every file (a domain without enums has no `types.go`).
- A domain may add its **own** files when its business logic does not fit the
  shared ones — e.g. `pricing.go`, `policy.go`, `state.go`. Prefer the shared files;
  add a new one only for logic that has no natural place in them, and name it
  after the concept it holds, not `utils.go` or `helpers.go`.
- Whatever the file, it stays inside the domain package and follows the same
  import limits (§1): stdlib, `internal/errs`, `internal/core/shared` — nothing else.
- Port methods take `ctx context.Context` first.
- Verb pairs: `Service` methods use business verbs (`Make`, `GetByID`, `EditByID`,
  `RemoveByID`); `DrivenRepository` uses storage verbs (`Create`, `ReadByID`,
  `UpdateByID`, `DeleteByID`). A list is `List` and `ListAfter` in both.
- The service holds business rules. A handler or repository never decides what the
  domain means.

### The shared kernel — `internal/core/shared`

`internal/core/shared` holds what **several domains** need in the same form, so it
is defined once instead of being duplicated in each domain. Its only purpose is to
prevent duplication between domains.

- Something enters `shared` only when at least two domains use it, or a rule
  requires one definition for all of them.
- Something used by a single domain stays in that domain, even if it looks
  generic. Something specific to one domain (a `game` constant, an app-only topic)
  never goes into `shared`.
- `shared` is part of the core: it imports only the standard library, and never a
  domain, an adapter, `config` or `infrastructure`. Domains may import it; it
  imports no domain.
- Group by concept, one package per concept (e.g. `shared/page` for pagination,
  `shared/money`), not a catch-all like `shared/model` or `shared/common`.
- Technical concerns (Kafka topic names, cache keys, table names) are not shared
  domain concepts; they belong to the adapter or config that uses them.

## 4. Use cases — `internal/usecase/`

**Everything that leaves the core leaves as a use case.** A use case is where
domains meet: it calls one or more domain services to carry out one action the
outside world asks for (log in, create a game, check health). Driving adapters
call use cases and nothing else from the core; a domain never reaches a driving
adapter directly.

- One package per capability: `internal/usecase/<capability>/` — `auth`,
  `gameadmin`, `gameevents`, `health`, … Package name lowercase, no `_`. What
  different people or programs ask for is a different capability, even of the same
  domain: admins call `gameadmin`, the message consumer calls `gameevents`.
- `<capability>.go` holds `type UseCase struct`, `New(...) *UseCase`, the
  unexported interfaces of the domain services it consumes (§2), and the shared
  output types. One file per action beside it: `create.go`, `get.go`, `update.go`.
- Each action is a method on `UseCase`: `CreateGame(ctx, CreateGameInput) error`,
  `GetGame(ctx, id) (*Game, error)`.
- **Input and output types belong to the use case** (`CreateGameInput`,
  `UpdateGameInput`, `Game`). Domain entities never cross into driving adapters;
  the use case maps between its types and the domain's, the adapter maps between
  its DTOs and the use case's types.
- A use case orchestrates; it does not hold business rules. Rules stay in the
  domain (§3) — e.g. the use case calls `game.ParseStatus`, it does not validate
  statuses itself. Coordinating several domains (call `user`, then `session`) is
  exactly what a use case is for.
- A use case that only forwards to one service is fine; it is still the only way
  out of the core.
- A use case never calls another use case. What two of them share belongs in a
  domain service.
- Tests: `<capability>_test.go`, against spies or fakes of the domain-service
  interfaces.

## 5. Driving adapters (inbound)

### HTTP — `internal/adapters/driving/http/`

```
http/
  system/        unversioned, the app's own endpoints: probes, web (/api)
  v1/
    api/         the v1 client contract: handlers (/api/v1)
    dto/         its request and response types
  middleware/    shared by every version
  httpreq/       reading a request: its body, the id in its URL, the part of a list
  httpres/       the response envelope
  reqctx/        values worked out once per request and kept on its context
  http.go        Register: middleware, /api and each /api/v<n>, on the router infrastructure built
```

- **Versioning.** Everything a client depends on lives under `v<n>/` — handlers,
  DTOs and their own `request.*` error sentinels; only what every version answers
  alike (`request.invalid_body`) lives in a shared package. A breaking change is a
  new version: copy `v<n>/` to `v<n+1>/`, change only what breaks, register it
  under `/api/v<n+1>`, and leave `v<n>` untouched until its clients are gone. Use
  cases are not versioned; a new version maps the same use case types differently.
  The app's own routes (probes, web) live in the unversioned `system/` package,
  so probes never move; `api` is only ever a versioned
  client contract. While one version exists `http.go` imports it as
  `api`; once two exist, each is imported as `apiv<n>`.
- **Probes.** Kubernetes' three, each through the health use case: `startupz`,
  `healthz`, `readyz`. `healthz` asks no dependency, so an outage never restarts the
  app. What they answer, and how a deployment sets them, is in ARCHITECTURE §7.
  A load balancer asks them every few seconds, so they stay out of the log: their
  paths are `http.Probes`, which the access log logs only when the status changes,
  and they go without `FailureLog` and `Recover`, since a 503 is their answer.
- One handler file per resource and audience: `v<n>/api/<resource>_<audience>_api.go`
  (`v1/api/game_admin_api.go`); in `system/`, one file per concern
  (`boilerplate_system.go`, `web_system.go`).
- A handler declares, in its own file, an unexported interface with the use case
  methods it calls (§2), holds a value of that interface, and maps DTOs to and
  from the use case's types (`toGameDTO`). It never imports `internal/core`. It is
  built by
  `New<Resource><Audience>Handler(srv)`, and exposes
  `RegisterRoutes(handle func(method, path string, h http.HandlerFunc))`: `Register`
  binds the group's prefix and middleware. Patterns follow `http.ServeMux`:
  `{id}` is read with `httpreq.ID`, any other wildcard with `r.PathValue`. A
  resource's routes are `/<resource>` and, for one of it, `/<resource>/{id}`, with
  no slash at the end. Its list is `GET /<resource>`, by page number (`httpreq.Page`
  → `dto.Page[T]`), and `GET /<resource>/feed`, by cursor (`httpreq.Cursor` →
  `dto.Feed[T]`); `dto.All` converts the items.
  A request body is read only with `httpreq.Decode`, which limits its size and
  checks it with the DTO's `Validate()`; the `binding:"required"` tags only mark
  required fields in Swagger.
- Routes are attached in `http.go`: public routes under `/api`, versioned
  routes under `/api/v1` (rate-limited by client address, which a proxy in front of
  the app hides unless `HTTP_SERVER_TRUSTED_PROXIES` names its network), admin routes
  under `/api/v1/admin/<resource>` (behind `middleware.AdminOnly`, which asks for the
  token of an admin).
  `Register` ends with the catch-all `/`, so a request no route takes is answered
  like any failure: 404, or 405 when its URL has a route for another method.
- Request and response types live in `v<n>/dto/<resource>_dto.go`, named
  `<Action><Resource>Request` / `<Action><Resource>Response`. A request's `Validate()`
  says which fields must be there (the client reads its text), and nothing about what
  they mean: that is the domain's. The fields of a partial update are pointers: nil leaves the value alone. So
  is a required number that may be 0, which would otherwise look like one left out.
- Every handler method:
  1. reads the request with `httpreq` (`ID`, `Decode`, `Page`, `Cursor`);
  2. maps the DTO to the use case's input type and calls the use case with
     `r.Context()`;
  3. answers only through `httpres` — `OK`, `Created`, `Accepted`, `NoContent`, or
     `Err` — and returns. It does not log: `middleware.FailureLog` logs every 5xx.
- Every handler method has Swagger annotations (`@Summary`, `@Tags`, `@Param`,
  `@Success`, `@Failure`, `@Router`). After changing them run `make swag`.
- Middleware lives in `middleware/<name>_middleware.go`.
- **Request-scoped values — `reqctx/`.** A value the HTTP layer works out once per
  request (when it arrived, later the authenticated user) is put on the request
  context by a middleware and read back by later middleware, handlers and
  `httpres` — never worked out twice. Each value gets a `Set<Name>`/`<Name>` pair
  over the package's unexported key type; no other package touches the context
  keys. Rules:
  - only the HTTP layer imports `reqctx`; use cases and the core never do;
  - a stored value is a `reqctx` type, never a domain entity (§4);
  - a value only decorates the request (timing, logging). A value that drives
    logic — who the user is — is read by the handler and passed in the use case's
    input, never fetched from the context further down;
  - `reqctx` is not a utilities package: helpers that do not live on the context
    get their own package, named after what they do.
- Middleware order, outermost first, on every route (a probe stops after `TraceID`): `RecoverAndReport`,
  `RequestTime` (so the duration covers the whole chain), `MetricsHTTP`, `TraceID`,
  `FailureLog` (so the failure it reports carries the trace id), `Recover` right
  before the handler. Then, under `/api/v1`, `RateLimit`; then, under
  `/api/v1/admin`, `AdminOnly`.
- Panics: `Recover` turns a panic in a handler into an ordinary 500
  (`errPanic` wrapping the panic value, with the stack of the panic) answered by
  `httpres.Err`, so `FailureLog` reports it and `MetricsHTTP` counts it like any
  other failure. `RecoverAndReport` is the last resort for a panic in a middleware,
  and reports it itself. Neither swallows
  `http.ErrAbortHandler` (re-panicked to `net/http`), and a client that hung up
  (broken pipe, connection reset) is neither answered nor reported.

### Kafka — `internal/adapters/driving/messageconsumer/`

Built like the HTTP adapter: it registers its routes, each behind its
middleware, on the router infrastructure built, and its handlers call use
cases through their own interfaces.

```
messageconsumer/
  event/         handlers, one file per domain (game_event.go): RegisterRoutes, one function per topic
  dto/           the messages it reads, matching docs/asyncapi.yaml
  middleware/    shared by every handler: TraceID
  messageconsumer.go  Register: middleware and every handler, on the router infrastructure built
```

- The router is `infrastructure/messaging.Router`, the message counterpart of
  `http.ServeMux`: one handler per topic, and a topic routed twice panics at
  start-up. The consumer subscribes to its `Topics()` and hands every message
  to `Dispatch`, so config holds the topic names and no list of subscriptions.
- The handler type is a function of plain Go types,
  `func(ctx, key, value []byte, headers map[string]string) error`. The
  standard library has no message type to share the way HTTP shares
  `http.Handler`, so infrastructure (`messaging.HandlerFunc`), `middleware`
  (`HandlerFunc`) and `event` (`handlerFunc`) each declare it as an alias:
  one type, and no adapter package imports infrastructure.
- A domain's handler (`event.GameHandler`) holds its use case interface and
  its topics struct (`GameTopics`, the mirror of `TopicsConfig.Game`, which
  bootstrap converts whole); `RegisterRoutes` hands each topic and its
  function to the router, as an HTTP handler hands each path. The function
  reads the payload into its `dto` type with the package's `decode` and calls
  the use case. Errors of the message layer itself are coded `message.*`.
- `Register(router, usecases, topics)` is the only list of handlers and wraps
  each in the middleware; `TraceID` first starts the trace from the
  `trace_id` header.
- A message that cannot be handled (malformed payload, use case error, a
  panic) returns an `errs` value. The consumer tries it three times, waiting
  longer each time, then copies it to its topic's dead-letter topic
  (`<topic>.dlt`, with the original key, value and headers plus `dlt.error`,
  `dlt.topic`, `dlt.partition`, `dlt.offset`) and marks it, so one bad message
  never blocks its partition. A message is marked only once it is handled or
  dead-lettered; when the dead-letter write fails, or the session ends between
  tries, it stays unmarked and is read again after the group rejoins.
- The `replay-dead-letters` job hands dead letters back to the app by itself:
  every 10 minutes, on the master instance (`APP_IS_MASTER`), it copies what
  reached the `.dlt` topics of the topics the app reads back to those topics,
  as it was first sent, plus a `dlt.replays` header that counts the replays. A
  message whose cause is over (a database that was down) is handled this time.
  One that fails again is logged as "message failed again after replay", and
  after 3 replays (`maxReplays` in the `boilerplate` domain) it is left in the
  `.dlt` topic: replayed forever, the messages the app can never handle would
  keep it from the others. The alert for it is a `TODO` at that log line.
- A message left there is lost when the topic's retention ends (Kafka's default
  is 7 days), so every consumed topic needs its `.dlt` topic, created with it
  and with a retention long enough for someone to act (30 days, say); the local
  broker creates topics on first use with the default, production brokers
  usually do not. Prometheus shows every write to a `.dlt` topic as the alert
  `KafkaDeadLetter` (`deployment/docker/prometheus/alerts.yml`).
- A replayed message arrives after the ones sent since it failed, and every
  group reading the topic gets it again: a consumer must not depend on the order
  between messages of different moments (a fact event carries the whole entity).
- Delivery is at least once — the consumer starts from the oldest offset, a
  retry or a replay hands the same message again, and Sarama commits only
  marked offsets — so a use case a message calls must be safe to repeat. The group
  id (`MQ_2_GROUP_ID`) is this application's identity; another service reading the
  same topic uses its own.

Every topic, written or read, is named once — a config key per topic
(`TopicsConfig`), passed by bootstrap to the publisher and the consumer — and
described once, as a channel with its message schema in `docs/asyncapi.yaml`.
That file is the contract other services read; the publisher's event struct
matches it, and a change to a message only adds fields.

### Scheduled jobs — `internal/adapters/driving/jobs/`

Time is an input like a request or a message. The engine is
`internal/infrastructure/scheduler` (gocron): it runs jobs on the master instance
only (`APP_IS_MASTER`), in `APP_TIMEZONE`, gives every run its own deadline,
never overlaps runs of one job, logs a job's error or panic, and on `Stop` waits
for running jobs. Off the master it runs nothing but still blocks until the
shutdown. It knows nothing about what a job does.

A job is a driving adapter:

- it calls a use case through its own interface, and holds no business logic;
- it returns an error (an `errs` value) instead of logging it — the engine logs;
- `Register(r registrar)` adds the jobs; `registrar` is the package's own
  interface with only the engine methods it uses (`Every`, `DailyAt`, `WeeklyAt`,
  `Cron`), so the package never imports infrastructure;
- bootstrap calls `jobs.New(<use cases>).Register(scheduler)`.

## 6. Driven adapters (outbound)

`internal/adapters/driven/<kind>/<domain>_<kind>.go` — `repository/game_repository.go`,
`cache/game_cache.go`, `publisher/<domain>_publisher.go`, `collector/boilerplate_collector.go`,
`limiter/boilerplate_limiter.go`, `hasher/user_hasher.go`, `token/user_token.go`,
`gateway/<service>_gateway.go`. `logging` and `tracing` are the exception: one
adapter serves every domain that declares the port. Apart from bootstrap, driven
adapters are the only layer that uses `internal/infrastructure`. What the adapters of
one package share — the seam on their infrastructure client, the package doc — lives
in a file of its own named after it (`publisher/producer.go`), never in one
domain's file, so adding or deleting a domain's adapter leaves it in place.

The app's health check goes through one port, `boilerplate.DrivenHealthChecker`,
implemented where each technology already lives: `repository/boilerplate_repository.go`
returns one checker per store (Postgres, Redis), `publisher/boilerplate_publisher.go`
one for the message queue. Each asks its dependency to answer and changes
nothing in it — the Kafka one asks for metadata and produces nothing. A new
dependency adds a checker; the service loops over them and does not change.

- The adapter receives registries (`*registry.DBRegistry`, `*registry.CacheRegistry`,
  `*registry.MessagingRegistry`), never raw config. A gateway receives the
  `*httpclient.Client` of its service, built in bootstrap from that service's config.
- The constructor takes what it needs from the registry once (`db.Postgres()`,
  `mq.KafkaProducer()`) and returns the error when it is missing, so a wrong
  config stops the start-up instead of failing a request. Registry getters never
  log `Fatal` and are not called per request.
- The Kafka producer is idempotent and waits for every in-sync replica
  (`acks=all`), which is only as safe as the topic's `min.insync.replicas`:
  production topics run with replication factor 3 and
  `min.insync.replicas=2`, or one ack is all a write gets. The local stack has
  one broker, so 1 and 1. Every message carries `trace_id` and `source`
  headers.
- Each file carries `var _ <domain>.Driven<Kind> = (*<Adapter>)(nil)`, so an adapter
  that misses a method of its port does not compile.
- SQL is written inline as `const query string`, with `$n` placeholders and
  `...Context` calls. Soft delete: `d_at = now()`; reads filter `d_at IS NULL`,
  and a unique rule is a partial unique index `WHERE d_at IS NULL`, so a
  deleted row never blocks a new one.
- **A transaction never leaves the repository.** What must be stored together is one
  method of the port, named after what it does (`CreateWithPlayers`); inside it, the
  adapter begins the transaction, does every write on it, and commits (the `sqlscan`
  helpers take a `*sql.Tx` as they take a `*sql.DB`). No port, service or use case
  ever sees one. Two domains that must change in one transaction are one domain; when
  they are not, one of them reacts to the other's event.
- **A change of something stored is one method of the port**,
  `UpdateByID(ctx, id, change func(*Entity) error)`: the repository reads the row
  `FOR UPDATE`, hands it to `change`, which is the domain's code, and writes the result
  in the same transaction. A service never reads, changes and writes back by itself:
  what another request changed in between would be undone.
- Reads go through `internal/infrastructure/database/sqlscan`, with one
  `scan<Entity>(row sqlscan.Row) (*<d>.Entity, error)` per entity, written once
  and passed to every helper: `One` (a single row), `All` (a whole list), `Page`
  (a page by number: count query + list query, returns the total) and `After` (a
  page by cursor). The helpers close the rows and check `rows.Err`.
- List queries never write `LIMIT`/`OFFSET`: `Page` and `After` append them. They
  need a stable `ORDER BY` (end it with the primary key). A cursor is the sort key
  of the last row, encoded with `sqlscan.EncodeCursor`; a cursor that does not
  decode is the domain's `ErrInvalidCursor`.
- List methods take and return the types of `internal/core/shared/page`
  (`page.Request` → `page.Result[T]`, `page.CursorRequest` → `page.CursorResult[T]`);
  the domain service normalizes the request before the repository sees it.
- **Caching** is a layer of its own between the service and the repository:
  `cache/<domain>_cache.go`. The service knows only its `DrivenRepository`; the
  cache implements that port and holds the next `DrivenRepository`, and bootstrap
  puts the repository into the cache and the cache into the service. A repository
  never holds a cache, and a domain never declares a port for one.
  - The cache takes `CacheRegistry.Cache()` (`*cacher.Cache`) and reads with
    `cacher.Read`, which goes on to the next layer on a miss, keeps what it found
    for a TTL tier from `cacher/const.go` — every value has a TTL — and hands each
    reader a copy of its own. Keys are `CACHE:<domain>:<query>:<id>`.
  - An `UpdateByID` passes the cache by: it begins from what is stored.
  - The next layer is a named field, never embedded, so a method added to the port
    does not compile until the cache says what it does with it.
  - After the next layer has changed something, call `Invalidate(key)` (or
    `InvalidateAll`): it drops the key on this instance and, over Redis pub/sub, on
    every other one. There is no local-only delete. An instance that misses the
    message (Redis briefly unreachable) keeps the old value until its TTL ends.
- Storage errors are translated to the domain's errors at the adapter boundary
  (`sql.ErrNoRows` → `ErrNotFound`, a unique violation on insert or update —
  `sqlscan.IsUniqueViolation` — → `ErrDuplicate`, anything else →
  `ErrInternal.Wrap(err)`).
- **Gateways — calling another service over HTTP.** One gateway per external
  service, implementing a `Driven<Service>` port of the domain that needs it.
  `httpclient.Client.Do` returns every complete response, whatever its status, and
  fails only when none arrives; the gateway decides what each status means and
  maps it to the domain's errors (404 → `ErrNotFound`, 5xx or a transport error →
  `ErrUnavailable.Wrap(err)`, …). It decodes the body with `Response.DecodeJSON`
  into its own unexported struct shaped like the service's schema, then builds the
  domain entity from it; neither the schema nor a status code leaves the gateway.
  The client sends the trace id itself. Retries are added per gateway, only for
  idempotent calls and transient failures.
- **Collectors — metrics.** A metric is a requirement of a domain like any other:
  the domain names what it counts in its `DrivenMetricCollector` port, the service
  offers it as a method, a use case calls it. The domain's collector
  (`collector/<domain>_collector.go`) defines the actual metrics — name, labels,
  buckets — with `metrics.Registry.MustCounter`/`MustGauge`/`MustHistogram` and
  keeps them as fields. `internal/infrastructure/metrics` is only the tool: one
  Prometheus registry and its `/metrics` handler; it holds no metric of its own.
  Bootstrap hands that handler to the HTTP layer (`Options.Metrics`), which
  mounts it at `/api/metrics`: the scrape format is the tool's, not a use case's.
  Metric names are `app_<what>_<unit>`, counters end in `_total`, and every label
  has a small, bounded set of values (a route template, never a raw URL or an id).

### The app domain

`internal/core/domain/<app>` is named after the application itself (`boilerplate`
in this repository) and holds what belongs to the app as a whole rather than to a
business domain: health checks, readiness, connection and request metrics, rate
limiting, traces, replaying dead letters. Its
adapters follow the same naming (`<app>_system.go`, `<app>_repository.go`, …).
Nothing of a business domain goes here: "it belongs to the whole app" means that it
would be there in an app with no business at all.

## 7. Wiring

Adding anything that has a port touches exactly these places:

1. `internal/adapters/driven/container.go` — a field in the struct of its kind
   (`Repository`, `Publisher`, `MetricCollector`, `RateLimiter`, `Hasher`,
   `Token`; add the struct for a new kind).
2. `internal/adapters/driving/container.go` — a `<Capability> *<capability>.UseCase`
   field. The container holds use cases only, never domain services.
3. `internal/bootstrap/bootstrap.go` — build the adapter in `initDriven*Adapters`; build the
   domain service and the use cases over it in `initUseCases`. What only one program
   needs is built in that program's file (`api.go`, `worker.go`), never here.
4. The list of its driving adapter: `http/http.go` for routes,
   `messageconsumer/messageconsumer.go` for topics, `jobs/jobs.go` for jobs.

Nothing else is wired anywhere: no `init()`, no global, no container that finds
things by name. Following a value from bootstrap to where it is used is reading
constructor calls.

### Start-up and shutdown

The app is three programs of one image, with one config:

| Program | Does | Its part of the wiring |
|---|---|---|
| `cmd/migrate` | brings the database tables up to date and ends | `bootstrap/migrate.go` |
| `cmd/api` | answers HTTP, probes and metrics included | `bootstrap/api.go` |
| `cmd/worker` | handles Kafka messages and runs the scheduled jobs; it has no port, and when it breaks it exits, to be started again | `bootstrap/worker.go` |

A deploy runs `migrate` first. The api and the worker never migrate: they refuse
to start while the database misses a migration they were built with. A database
that is ahead of them is fine, since during a deploy the old copies are still
running.

- A `main` is one line, `os.Exit(bootstrap.API())`, and the only place that ends
  the process. Nothing else calls `Fatal` or `os.Exit`; errors are returned up to
  `start` (`bootstrap/process.go`), how every program begins, so every deferred
  cleanup runs.
- `initialize` (`bootstrap/bootstrap.go`) builds what the api and the worker
  share; when it fails it closes what it had already opened.
- `App.run(ctx, components...)` starts the components that take work in — the
  api's HTTP server, the worker's Kafka consumer and scheduler, the cache
  invalidation listener of both — and blocks
  until SIGINT/SIGTERM or until one of them fails, returns or panics. Either way
  the whole program shuts down, in this order, within `HTTP_SERVER_TIMEOUT_SHUTDOWN`:
  1. stop taking work in and wait for the work in flight (requests, messages,
     running jobs);
  2. then close what that work uses: producers, cache, databases.

  A second signal kills the process at once.
- A new long-running component (a second consumer, a gRPC server) is added to
  the components its program passes to `run`: its `run` blocks until ctx is done (or its
  `stop` is called) and then returns nil. A new resource that must be released
  is added to `closers`, in closing order.

## 8. Errors

The core, the use cases and the adapters return errors of one package:
`internal/errs`. There are two exceptions, which return plain Go errors
(`errors.New`, `fmt.Errorf("...: %w", err)`, exported sentinels):

- `internal/infrastructure` and `pkg`: the adapter that calls them wraps their error
  onto a domain's;
- start-up and shutdown — `internal/config`, bootstrap and the constructors it calls:
  their errors end in the program's log and stop the process, and never reach a
  client.

An `*errs.Error` carries:

| Part | What it is | Who sees it |
|---|---|---|
| Kind | the category: `KindInvalid`, `KindUnauthorized`, `KindForbidden`, `KindNotFound`, `KindConflict`, `KindTooManyRequests`, `KindUnavailable`, `KindTimeout`, `KindMethodNotAllowed`, `KindInternal` (zero value) | client, as `error.reason` and the HTTP status |
| Code | stable machine-readable code, part of the API contract: `<domain>.<snake_case>` (`game.not_found`); defaults to the kind's name | client, as `error.code` |
| Message | a short sentence safe to show to a user | client, as `error.message` |
| Cause + stack | the underlying error and where `Wrap` was called | logs only, **never** the client |

Rules:

- Each domain declares its sentinels once, in `errors.go`, with a constructor per
  kind: `var ErrNotFound = errs.NotFound("game.not_found", "game not found")`.
- Attach a cause with `Wrap`: `return game.ErrNotFound.Wrap(err)`. `Wrap` returns a
  copy; the sentinel is never modified, and `errors.Is(err, game.ErrNotFound)` stays
  true through `Wrap` and any `fmt.Errorf("%w")` on the way up.
- When the client needs to know more than the sentinel says, `WithMessage` gives a copy
  another message (`invalid request body: missing name`); it too still matches.
- Callers branch with `errors.Is` against sentinels, never by comparing strings.
- A code, once released, never changes meaning; a new case gets a new code.
- Errors of the transport itself (bad body, bad id, rate limit) are sentinels
  of the adapter (`httpreq/errors.go`, the middleware's own file), coded
  `request.<snake_case>`; app-level ones are coded `app.<snake_case>`.
- Kind → status is mapped in one place, `statusOf` in `httpres`; never build a
  status by hand. `internal/errs` itself knows no transport.
- Handlers answer failures only with `httpres.Err(w, r, err)`. It sends status,
  code, reason and message, and keeps the error for `middleware.FailureLog`, which
  reports every 5xx once, with its cause and stack; a 4xx is the client's mistake
  and is not logged. An error that is not an `*errs.Error` is answered as
  `500 internal` with a generic message: a raw driver error never reaches a client.

Error body:

```json
{"metadata": {"trace_id": "…", "status_code": 404, …},
 "error": {"code": "game.not_found", "reason": "not_found", "message": "game not found"}}
```

## 9. Configuration

Two kinds of value, two places:

| Value | Lives in | Example |
|---|---|---|
| read from the environment | `internal/config`, one `<area>_config.go` per area | DB host, HTTP timeouts, Kafka topics, JWT signature |
| fixed in code (tuning, keys, defaults) | `const.go` beside the package that uses it | `cacher/const.go` (ristretto sizes, TTL tiers, invalidation keys), `ratelimiter/const.go` |

- `internal/config` is the only package that reads the environment, and only when
  a program starts (`bootstrap/process.go` calls `config.Load()`): there is no
  `init()` and no package-level state. Bootstrap hands each
  constructor the part it needs (`cfg.Databases`, `cfg.App.Timezone`, …). Nothing
  else reaches for config.
- An `<area>_config.go` holds the `<Area>Config` struct and its
  `init<Area>Config(e *env)`; key names are constants in `env.go`
  (`env<Area><Name>`), read with one of:

  | Helper | Reads | When the key is not set |
  |---|---|---|
  | `e.required(key, "")` | text | the app does not start |
  | `e.str(key, def)` | text, as it is | `def` |
  | `e.oneOf(key, def, allowed...)` | text, one of `allowed` | `def` |
  | `e.int(key, def)` | a whole number | `def` |
  | `e.port(key)` | a port | the app does not start |
  | `e.bool(key)` | true or false | false |
  | `e.networks(key)` | networks, separated by commas | none |

- **An address, a name or a secret has no default**: a service that misses a key must
  stop, not reach something else by accident. A password is checked with `e.required`
  but read with `e.str`, because `required` trims it.
- The stage comes from `APP_ENV`, read from the process environment **before**
  `.env` is loaded — `.env` is loaded only when the stage is `local`.
- A default applies only to a key that is not set. A value that is set but does
  not parse is an error, never silently replaced by the default. Rules that span
  keys or depend on the stage go in `validate` (e.g. `APP_ADMIN_TOKEN` is
  required on `test` and `dev`, where Swagger is served). `Load` returns every
  problem at once, each naming its key.
- Config is tested through `load(lookup)` with a map, never the real environment.
- `internal/infrastructure/<x>` receives its env values as constructor arguments
  (config types are fine) and keeps its fixed values in its own `const.go`.
- `pkg/`, `logger`, `traceid` and `metrics` never import `internal/config`; they get
  their settings as arguments (`logger.Config{Level: …, Local: …}`).
- Every key read by the code exists in `.env.example`, with the same name, and in the
  table of ARCHITECTURE §6; one the containers need is also in the environment of the
  compose file's `migrate` service.
- Invalid config fails at start-up, never at first use.

## 10. Database migrations

`migrations/<NNNN>_<verb>_<object>.up.sql` at the repository root, four-digit
sequence, e.g. `0001_create_game_table.up.sql`. Tables are plural snake_case
(`games`), columns snake_case, with `c_at`, `u_at`, `d_at` for audited tables.
Times are `TIMESTAMPTZ`, never `TIMESTAMP`, which drops the zone a value came
with; ids are `BIGINT GENERATED ALWAYS AS IDENTITY` (Go's `int`); strings are
`TEXT`, unless the domain has a length rule. A type or table one domain owns is
created in that domain's migration; `0000` holds only what every table shares
(the `u_at` trigger function).

- Migrations only go forward: there is no `.down.sql`. A change is undone by a new
  migration.
- **From the project's first deploy on, a migration is never edited**; a change is a
  new migration. Before it, fix the migration itself instead of adding an `ALTER`,
  and start over with an empty database (`make reset-docker`).
- **A migration leaves the tables usable by the version of the app before it**, which
  still runs while it is deployed. Renaming a column is three deploys: add the new
  one, move over to it, drop the old one.

## 11. Logging and context

- The logger (`internal/infrastructure/logger`) is built once, as a program starts, with
  `logger.New` (`APP_LOG_LEVEL`: `trace` … `error`, empty: trace on local, info
  elsewhere) and **injected**: an infrastructure client, a driven adapter or
  bootstrap receives `*logger.Logger` in its constructor. There is no global
  logger. Tests pass `logger.Nop()`.
- Every call takes the context: `c.log.Warn(ctx, "cache set dropped", "key", key)`
  — key/value pairs, lowercase messages; the line carries the
  context's trace id. Code without a request context passes `context.Background()`.
- **Who logs what.**
  - *Every request*: one access-log line from `infrastructure/httpserver`
    (method, path, status, duration, trace id).
  - *A failure returned as an error* (a query, a call that went wrong): the
    adapter returns `ErrInternal.Wrap(err)` and does **not** log it. `httpres.Err`
    hands the error to the request's recorder (the response writer the middleware
    share); `middleware.FailureLog` reports every 5xx
    through the `monitoring` use case to `boilerplate.ReportFailure`, which logs
    it once with its cause and stack. So no adapter has to remember to log.
  - *A panic in a handler*: the same path — `Recover` makes it a 500 that
    `FailureLog` reports with the panic's stack (see §5).
  - *A failure that is not returned* (an invalidation message not sent, a dropped
    cache write): the client or adapter logs it where it happens.
  - *A business event*: the domain service, through its own `DrivenLogger` port
    (`Info`, `Error`), implemented by `internal/adapters/driven/logging` (which
    uses `Logger.Skip(1)` so the line names the service).
  - Driving adapters and use cases do not log; `httpres` only answers.
- Log only what answers a question about the program's behaviour; counts belong
  in metrics.
- `ctx` is passed down every call; never store it in a struct.
- The trace id is a technology like the others: `internal/infrastructure/traceid`
  puts it in the context and reads it (the logger, `httpclient` and the Kafka
  producer read it there). Entry points reach it the usual way — the `tracing`
  use case → `boilerplate.StartTrace` → `DrivenTracer` → `driven/tracing` — and
  call it before anything else runs. `Start(ctx, incoming)` returns the context
  carrying the id, and the id: `incoming` when it is 1–128 chars of
  `[A-Za-z0-9._-]`, a fresh one otherwise.
  - HTTP: `middleware.TraceID` passes the `X-Trace-ID` request header, keeps the
    id in `reqctx` for `httpres` and echoes it in the response header;
  - Kafka: the producer writes it in the `trace_id` header; the consumer passes
    that header back to `Start`;
  - scheduled jobs: each run calls `Start` with no incoming id.
- The trace id is never a Kafka message key nor any other business value.

## 12. Tests

- Test files sit beside the code: `<file>_test.go` (§16).
- The name of a test is a sentence about what the code does
  (`TestAnAdminReachesTheAdminRoutes`); when it fails, the name says what broke.
- Table-driven where the cases check one behaviour, with at least one failure case.
- A bug fix starts with a test that reproduces the bug.
- Each layer is tested against a fake of the next one, written by hand in the test
  file; there is no mocking library:

  | What | Against | Example |
  |---|---|---|
  | a domain service | fakes of its driven ports | `game/service_test.go` |
  | a use case | a spy of the service | `gameadmin/gameadmin_test.go` |
  | a handler | a spy of the use case, with `httptest` | `v1/api/game_admin_api_test.go` |
  | a message handler, a job | a spy of the use case | `event/game_event_test.go`, `jobs/jobs_test.go` |
  | a cache | a fake of the repository behind it | `cache/game_cache_test.go` |
  | a publisher | a spy of the producer | `publisher/game_publisher_test.go` |
  | a gateway | `httptest.NewTLSServer` | `httpclient/httpclient_test.go` |
  | a repository, a migration | **a real Postgres** | `tests/integration/` |
  | config | a map in place of the environment | `config/config_test.go` |
  | that every route and topic is mounted | a spy router | `http/http_test.go`, `messageconsumer/messageconsumer_test.go` |

- Integration tests live under `tests/integration/`, behind the `integration` build
  tag. `make test-integration` runs them on a throwaway Postgres, with a database of
  its own for each test (`newDB`); `make check` only lints them, so run them after
  changing SQL.

## 13. Formatting and lint

One tool, pinned in the Makefile (`GOLANGCI_LINT_VERSION`): golangci-lint v2,
configured in `.golangci.yml`, lints and formats.

- `make format` rewrites the code (gofumpt with extra rules, gci with the
  module's imports in their own group, golines at 100 columns) and tidies
  `go.mod`.
- `make lint` verifies the config, then lints, test files included.
- `make check` is what a commit must pass, and never writes a file: format
  diff, `go mod tidy -diff`, `go build`, `make lint`, `go test -race`.
  `make precommit` is `format` then `check`.
- The pre-commit hook (enable it once with `make at-first`) refuses a commit
  while a Go file, `go.mod` or `go.sum` has unstaged changes or a Go file is
  untracked — the checks read the working tree, so it must equal the commit —
  then runs `make check`. It never rewrites files: run `make format` and stage.
- `make vuln` runs govulncheck: it fails when the code calls something, in Go or
  in a module, with a known vulnerability. It needs the network, so `make check`
  leaves it out; run it after changing `go.mod` and before a release.
- The `go` line of `go.mod` and the `golang` image of the Dockerfile name the
  same version: the image builds nothing newer than itself.
- A config key golangci-lint does not know fails `make lint`; never leave one
  in `.golangci.yml`.
- `dupl`, which reports code that is written twice, does not look at tests and
  `internal/adapters`: there the files of two domains are alike on purpose (§17).

## 14. Commits and branches

- Conventional Commits, in English:
  `<type>(<scope>): <subject>` — types `feat`, `fix`, `refactor`, `test`, `docs`,
  `chore`, `style`, `perf`, `ci`. Subject imperative, lowercase, no trailing period,
  at most 72 characters. The body says why, not what.
- Branches: `<type>/<short-slug>` (with a tracker key when the project has one:
  `<type>/<KEY>-<n>-<slug>`).
- An issue is closed by the merge request (`Closes #n`), never by a commit; commits
  reference it with `References: #n`.

## 15. Language

Everything in the repository — code, identifiers, comments, docs, commit messages,
merge requests — is in English.

## 16. File names

The name of a file says what is in it, and one of these rules makes it:

1. **A folder with one file per subject** (a domain, an endpoint, an area of
   config): the subject first, then the folder, `<subject>_<folder>.go`. Every
   file of a domain then begins with its name, and the name alone tells which
   folder it is from.

   | Folder | File |
   |---|---|
   | `driven/repository`, `cache`, `publisher`, … | `game_repository.go`, `game_cache.go`, `game_publisher.go` |
   | `http/v<n>/api` | `game_admin_api.go`, `auth_api.go` |
   | `dto` | `game_dto.go` |
   | `messageconsumer/event` | `game_event.go` |
   | `http/system` | `web_system.go` |
   | `middleware` | `rate_limit_middleware.go` |
   | `config` | `jwt_config.go` |
   | `registry` | `db_registry.go` |

   What the files of such a folder share is named after itself
   (`publisher/producer.go`, `middleware/recorder.go`, `config/env.go`).
2. **A folder that is one thing**: its main file has the folder's name
   (`jwt/jwt.go`, `gameadmin/gameadmin.go`). Another file is named after its part
   of it, without the folder (`database/postgres.go`, `gameadmin/create.go`).
3. **Names that mean the same everywhere**: `main.go`, `container.go`, `const.go`,
   `errors.go`, and in a domain `entity.go`, `types.go`, `port.go`, `service.go`
   (§3). Never `utils.go`, `helpers.go` or `common.go`.
4. **Tests**: the file's name with `_test` (`game_cache_test.go`). What the tests
   of a folder share goes in `helpers_test.go`.

Words are lowercase, with `_` between them; a folder is a package name, so it has
none. No name ends in a system or a processor (`_linux.go`, `_arm64.go`): Go builds
such a file only there.

## 17. Keeping the structure as the app grows

The structure lasts as long as every new thing has one obvious place. The steps for
adding one are in [WORKFLOW.md](WORKFLOW.md), which begins with a table of what goes
where. This section is for the moments in between, when an exception is tempting.

### The test of the structure

**A domain can be deleted.** Every file of it has its name
(`git ls-files | grep game`), and outside those files it is only a line or two in the
places that wire it (§7), its config keys, and the tests that list the routes and the
topics. If deleting `game` would break `user`, or a file not named after `game` would
have to be rewritten, something is in the wrong place.

### One domain or two

A thing is a **domain of its own** when it has a life of its own: it is made, changes
and ends by itself, and usually has its own table. What lives and dies with an entity
(its status, its address, the lines of an order) is part of that entity's domain,
even with a table of its own.

A domain never imports another. When it needs something of another, take the first
that fits:

1. **Only its id.** `game.Entity` has a `DefaultLeagueID int`, not a league.
2. **A fact, as an argument.** The use case asks one domain and hands the answer to
   the other: it reads the customer's credit from `customer`, then calls
   `order.Place(ctx, o, credit)`. The rule ("not above the credit") stays in `order`,
   which decides.
3. **Later.** The first domain publishes an event, and a use case that reads it calls
   the second (WORKFLOW F).

### When something gets big

| When | Do | Not |
|---|---|---|
| `service.go` is hard to read | move one concept to a file of its own in the same package (`pricing.go`); it stays the same `Service` | `utils.go`; a package inside the domain |
| half of a service's methods use one set of ports, and half another | two domains | a service with ten ports |
| one use case package serves two kinds of people | one package for each (`gameadmin`, `gameplay`), and one handler file for each | a parameter `isAdmin` |
| a folder has many files (`repository/`) | leave it; the names keep each domain's together | a folder per domain inside it |
| `initUseCases` or `http.go` is long | leave it; it is a list, and the only one | a framework that wires by itself |

### When two things look alike

- **Two domains' files look alike: leave them.** The repositories of two domains have
  the same shape and different reasons to change. A generic repository or a base
  handler saves lines once, and every later difference has to fight it.
- **The technical part is the same: share it**, in a package or file named after what
  it does, never inside one domain's file. This is where it already is:

  | What | Where |
  |---|---|
  | running SQL and reading its rows | `infrastructure/database/sqlscan` |
  | reading requests, answering them | `http/httpreq`, `http/httpres` |
  | the types of a list in the API | `http/v<n>/dto/dto.go` |
  | what every publisher needs of Kafka | `driven/publisher/producer.go` |
  | reading a message | `messageconsumer/event/event.go` |

- **The idea is the same in several domains** (a page of a list, an amount of money):
  one package in `internal/core/shared` (§3).

### When a layer is in the way

| It is tempting to | It costs | Instead |
|---|---|---|
| call a service from a handler, since the use case only forwards | the next change has two ways in | write the one line |
| give the use case a repository, to skip a service method | the rule that comes next year has no place | a service method |
| answer with an entity | renaming a field breaks clients | use case type, then DTO |
| put a rule in SQL (`WHERE price > 100`), a DTO or a handler | it holds on one path only, and no test sees it | the domain; the limit becomes an argument of the query |
| check for a cache, a retry or a metric inside a service | it is mixed with the rules for good | a layer in front of the port (WORKFLOW G5), or a port of its own |
| start a goroutine in a handler or a service | it is lost at shutdown, with no one to see it fail | an event the worker reads, or a job |
| pass the user through the context | the signature no longer says what is needed | a field of the use case's input |
| read the environment where the value is needed | the app starts, and fails at the first call | config, and a constructor argument |
| add `common`, `utils` or `helpers` | everything ends up there | a name that says what it does |
| add an interface beside its struct, for a test | two things to change for each method | the caller declares what it calls (§2) |

### Before a change is merged

- [ ] The check of §1 prints nothing.
- [ ] Each new file is where its name says (§16), and nothing generic is in a file
      named after a domain.
- [ ] Each new rule of the business is in a domain, with a test beside it.
- [ ] Each new interface is beside its caller, and has only the methods it calls.
- [ ] Each error a client can get has a code (§8), and no raw error is returned.
- [ ] What a message or a job calls is safe to repeat.
- [ ] A new key is in `.env.example`, a new topic in `asyncapi.yaml`, a new route in
      Swagger, and a new migration works with the version before it.
- [ ] `make check` is green, and `make test-integration` if SQL changed.
- [ ] The documents still say what the code does.

### When a rule itself is in the way

Change it here, for all of the code, in the same commit. A rule broken in one place
only is how the structure begins to go.

A project is a copy of the boilerplate and shares no history with it. A fix that
belongs to every project is made in the boilerplate too, by hand.
