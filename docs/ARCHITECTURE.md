# Architecture

How the service is built and how it behaves when it runs. The rules that keep it
this way are in [CONVENTION.md](CONVENTION.md); the steps for changing it are in
[WORKFLOW.md](WORKFLOW.md).

1. [Goals](#1-goals)
2. [Style: hexagonal (ports & adapters)](#2-style-hexagonal-ports--adapters)
3. [Run time](#3-run-time): [start-up](#31-start-up), [an HTTP request](#32-an-http-request), [a Kafka message](#33-a-kafka-message), [a scheduled job](#34-a-scheduled-job), [shutdown](#35-shutdown)
4. [Cross-cutting concerns](#4-cross-cutting-concerns)
5. [Data](#5-data)
6. [Configuration and stages](#6-configuration-and-stages)
7. [Deployment](#7-deployment)
8. [Decisions](#8-decisions)
9. [Known gaps](#9-known-gaps)

---

## 1. Goals

- **The business code knows nothing of its surroundings.** It depends on
  interfaces it declares itself, never on HTTP, SQL, Redis or Kafka.
- **A technology can be swapped.** Another database, broker or router touches its
  own package and one adapter, not the business code.
- **Everything is tested without a stack.** Each layer is tested against a fake of
  the next one; only the SQL needs a real database.
- **It never runs half-ready.** A missing setting, a dependency that does not
  answer or a database without its tables stops the start-up, with a message that
  names the problem.
- **Every project has the same shape.** A project started from this boilerplate
  keeps its layout, so whoever knows one knows them all.

## 2. Style: hexagonal (ports & adapters)

```
            DRIVING ADAPTERS              CORE                        DRIVEN ADAPTERS         INFRASTRUCTURE
            call the app                  is the app                  are called by the app   the technologies

 request ─► http ────────────┐                                     ┌─ cache ─► repository ──► Postgres, Redis
 message ─► messageconsumer ─┼─► use case ─► service ─► driven port┼─ publisher ────────────► Kafka
 time ────► jobs ────────────┘                                     ├─ collector ────────────► Prometheus
                                                                   └─ limiter, hasher, … ───► Redis, bcrypt, …

                  bootstrap builds all of it and plugs one part into the other
```

Something from outside (a request, a message, the clock) reaches a **driving
adapter**. It calls a **use case**, the only way into the app. The use case calls
the **service** of one or more domains, where the business rules are. What a
service needs from outside (to store something, to send an event) it asks for
through a **driven port**, an interface it declares itself. A **driven adapter**
implements that port on a technology from **infrastructure**.

| Part | Package | Its job | It never |
|---|---|---|---|
| Driving adapter | `internal/adapters/driving` | turns an input from outside into a call of a use case, and the result into an answer | decides anything about the business; sees an entity |
| Use case | `internal/usecase/<capability>` | carries out one action the outside asks for, calling the domains it needs | holds a business rule; knows who called it |
| Domain | `internal/core/domain/<d>` | the entity, its rules, its errors, its service, and the ports the service needs | imports a technology, or another domain |
| Shared kernel | `internal/core/shared` | what several domains need in the same form (`page`) | knows a domain |
| Driven adapter | `internal/adapters/driven/<kind>` | implements a domain's port on a technology, and turns its errors into the domain's | decides anything about the business |
| Infrastructure | `internal/infrastructure/<tech>` | connects to a technology, configures it, owns it | knows the business |
| Registry | `internal/infrastructure/registry` | opens the clients at start-up, hands them to the adapters, closes them | |
| Bootstrap | `internal/bootstrap` | the only place that knows every concrete type; builds and connects them | holds logic |
| Config | `internal/config` | reads and checks the environment, once | is read by anyone but bootstrap |
| Errors | `internal/errs` | the one error type | knows HTTP |

**Dependencies point inward.** An adapter imports the core; the core imports no
adapter. What makes that possible is that **an interface belongs to whoever calls
it**: the `game` service declares `DrivenRepository`, so the repository depends on
the service's package and not the other way round (CONVENTION §2).

### The domains

| Domain | What it is | In a new project |
|---|---|---|
| `boilerplate` | the *app domain*: what belongs to the app as a whole, such as probes, request metrics, rate limiting, traces, replaying dead letters | stays, under the project's name |
| `user` | people who log in, and what they may do | stays |
| `game` | the worked example, with one of everything: CRUD, two kinds of list, a cache, an event sent and an event read | becomes the project's first domain |

### One request through the files

`POST /api/v1/admin/game`, the path every feature takes:

| | File | What happens there |
|---|---|---|
| 1 | `driving/http/http.go` | the route and its middleware |
| 2 | `driving/http/v1/api/game_admin_api.go` | `create` reads the body into `dto.CreateGameRequest` and calls the use case with a `gameadmin.CreateGameInput` |
| 3 | `usecase/gameadmin/create.go` | `CreateGame` builds a `game.Entity` from the input and calls the domain |
| 4 | `core/domain/game/service.go` | `Make` checks the entity's rules, stores it, sends its event |
| 5 | `driven/cache/game_cache.go` | is the `DrivenRepository` the service was given; a create only passes through |
| 6 | `driven/repository/game_repository.go` | runs the `INSERT`; a unique violation becomes `game.ErrDuplicate` |
| 7 | `driven/publisher/game_publisher.go` | writes the event to `game.created`, keyed by the game's id |
| 8 | back in the handler | `httpres.Created`, or `httpres.Err` with whatever error came back |

## 3. Run time

The app is **three programs in one image**, with one configuration:

| Program | Does | Connects to | Ends |
|---|---|---|---|
| `cmd/migrate` | brings the database tables up to date | Postgres | when it is done |
| `cmd/api` | answers HTTP: the API, the probes, the metrics, Swagger | Postgres, Redis, Kafka (to send) | when told to |
| `cmd/worker` | handles Kafka messages and runs the scheduled jobs; it has no port | Postgres, Redis, Kafka (to send and to read) | when told to |

### 3.1 Start-up

Each `main` is one line, `os.Exit(bootstrap.API())`. `start`
(`bootstrap/process.go`) begins every program the same way:

1. the process clock is set to UTC;
2. a context is made that carries a trace id and ends on SIGINT or SIGTERM; a
   second signal kills the process at once;
3. `config.Load` reads and checks the environment;
4. the logger is built.

The api and the worker then share `initialize` (`bootstrap/bootstrap.go`), in this
order:

1. the metrics registry;
2. the databases: connect to Postgres and Redis and ping them, then check that the
   tables are up to date;
3. the cache, the rate limiters, the Kafka connections;
4. the driven adapters on them: repositories (each behind its cache, when it has
   one), publishers, the metric collector, the rate limiter, the password hasher,
   the token issuer;
5. the domain services on the adapters, and the use cases on the services.

When a step fails, everything already open is closed and the program ends with
code 1. Then each program adds its own part:

- **api** (`bootstrap/api.go`): creates the first admin if there is no user with
  that username, builds the router, mounts the routes on it, starts the server;
- **worker** (`bootstrap/worker.go`): mounts the message handlers on the message
  router, adds the jobs to the scheduler, starts both.

Both also start the listener that drops cached values other instances changed.

**What stops a start-up**, always with a line that says why:

| | The message begins with |
|---|---|
| a required key is missing, or a value does not parse (all of them are listed at once) | `config:` and the key |
| Postgres, Redis or Kafka does not answer | `failed to connect …` |
| `migrate` did not run | `the database has no tables yet: run migrate first` |
| the app is newer than the database | `the database is at migration … and the app needs …: run migrate first` |
| a migration broke half-way | `migration … of the database failed half-way: repair it by hand` |
| `JWT_SIGNATURE` has fewer than 32 characters | `jwt: secret must be at least 32 bytes` |
| the first admin's password breaks the rules | `first admin:` |

After the start-up, a dependency that goes down no longer stops the app: it stops
being *ready* (§7) until the dependency is back.

### 3.2 An HTTP request

```
 request
    │   access log                  one line per request: method, path, status, duration, trace id
    ▼
 router ── no route takes it? ──►   404, or 405 when the URL exists for another method
    │
    │   RecoverAndReport            the last net for a panic anywhere below
    │   RequestTime                 when the request arrived
    │   MetricsHTTP                 counts it, and how long it took
    │   TraceID                     takes X-Trace-ID, or makes one; sends it back in the answer
    │   FailureLog                  logs every 5xx once, with its cause and stack
    │   Recover                     turns a panic of the handler into a 500
    │
    │   RateLimit                   only under /api/v1:        too many → 429
    │   AdminOnly                   only under /api/v1/admin:  no token → 401, not an admin → 403
    ▼
 handler ─► use case ─► service ─► …
    │
    ▼
 httpres                            the envelope below
```

Every JSON answer has the same envelope:

```json
{"metadata": {"trace_id": "…", "request_time": "…", "response_time": "…",
              "duration_ms": 1.2, "message": "game found", "status_code": 200},
 "data": {"game": {"id": 1, "name": "cup"}}}
```

and a failure has `error` in place of `data`. Clients branch on `code`, which never
changes meaning:

```json
{"metadata": {"trace_id": "…", "status_code": 404, "duration_ms": 0.8},
 "error": {"code": "game.not_found", "reason": "not_found", "message": "game not found"}}
```

| Kind of error (`reason`) | Status |
|---|---|
| `invalid` | 400 |
| `unauthorized` | 401 |
| `forbidden` | 403 |
| `not_found` | 404 |
| `method_not_allowed` | 405 |
| `conflict` | 409 |
| `too_many_requests` | 429 |
| `internal` | 500 |
| `unavailable` | 503 |
| `timeout` | 504 |

The routes:

| Route | Who | What |
|---|---|---|
| `GET /api/startupz`, `/api/healthz`, `/api/readyz` | anyone | the probes (§7) |
| `GET /api/metrics` | anyone | Prometheus metrics |
| `GET /api/swagger/` | basic auth, not on prod | the API's documentation |
| `GET /api/web/a` | anyone | the example of an HTML page |
| `POST /api/v1/auth/login` | anyone | username and password → token |
| `POST /api/v1/admin/game` | admin | create |
| `GET /api/v1/admin/game?page=1&size=20` | admin | list, by page number |
| `GET /api/v1/admin/game/feed?after=…&size=20` | admin | list, by cursor |
| `GET`, `PATCH`, `DELETE /api/v1/admin/game/{id}` | admin | read, change, delete one |

A request body is at most 1 MB. A list answers 20 items unless asked otherwise, and
at most 100.

### 3.3 A Kafka message

**Sending.** A service calls its event port after the change is stored; the
publisher turns the entity into the JSON that `docs/asyncapi.yaml` describes and
writes it, keyed by the entity's id, so the events of one entity stay in order. The
producer waits until every in-sync replica has the message. Each message carries
the headers `trace_id` and `source` (the service that sent it). Storing and sending
are two steps: when the sending fails, it is logged and that event is lost (§9).

**Receiving.** The worker subscribes to the topics its handlers are mounted on:

```
 game.created ─► router ─► TraceID ─► event.GameHandler ─► use case gameevents ─► service
                    │
                    │  error or panic: try again after 1 s, then after 2 s
                    │  still failing:
                    ▼
            game.created.dlt      the same message, plus why and where it failed
                    │
                    │  every 10 minutes the job replay-dead-letters sends it back
                    │  to game.created; after 3 replays it stays where it is
                    ▼
            logged: "message failed again after replay"
```

- The place in a topic is committed only after a message was handled or set aside,
  so a crash reads a message twice rather than losing it. **What a message causes
  must be safe to repeat.**
- One message that cannot be handled never blocks the ones behind it.
- When Kafka is down the worker keeps running and joins its group again.

### 3.4 A scheduled job

The worker's scheduler runs the jobs only where `APP_IS_MASTER=true`, so one
instance runs them. Times of day are in `APP_TIMEZONE`. A run ends after 2 minutes
at the latest, two runs of one job never overlap, and a job that fails or panics is
logged and runs again at its next time.

| Job | Every | Does |
|---|---|---|
| `health-check` | 5 minutes | asks every dependency; one that is down is logged |
| `replay-dead-letters` | 10 minutes | gives the messages that failed another chance (§3.3) |

### 3.5 Shutdown

A shutdown begins with SIGINT or SIGTERM, or when a part of the program (the
server, the consumer, the scheduler) fails. All of it must fit in
`HTTP_SERVER_TIMEOUT_SHUTDOWN`:

1. the parts that take work in stop, and the work in flight is finished. The HTTP
   server first answers `readyz` with 503 for `HTTP_SERVER_SHUTDOWN_DRAIN`, still
   serving, so the load balancer stops sending requests before the door closes;
2. then what that work uses is closed: Kafka, the cache, the databases.

The exit code is 0 for a requested, clean stop and 1 otherwise, so whatever runs
the program starts it again.

## 4. Cross-cutting concerns

| Concern | How it works here | Rules |
|---|---|---|
| **Errors** | one type, `errs.Error`: a kind (decides the status), a code and a message (the client sees both), a cause (only the log sees it). Domains declare sentinels and wrap causes on them. A raw driver error never reaches a client. | CONVENTION §8 |
| **Logs** | structured lines (JSON; readable text on `local`), each with the trace id. Every request is one line. Every 5xx is logged once, by `FailureLog`, so no code logs the error it returns. | CONVENTION §11 |
| **Traces** | one id follows a unit of work: from the `X-Trace-ID` header, to every log line, to the `trace_id` header of the messages it sends, to the calls it makes to other services. A job run gets a new one. | CONVENTION §11 |
| **Metrics** | Prometheus, at `/api/metrics` of the api: `app_active_connections`, `app_http_requests_total`, `app_http_request_duration_seconds`. The worker exposes none. | CONVENTION §6 |
| **Rate limit** | 2 requests a second, bursts of 4, for each client address, under `/api/v1`. All the instances count together in Redis; while Redis does not answer within 200 ms, each counts for itself. | `ratelimiter/const.go` |
| **Client address** | the address that connected, unless that is a proxy of `HTTP_SERVER_TRUSTED_PROXIES`; then the one the proxy reports in `X-Forwarded-For`. | §6 |
| **Login** | a password is stored as a bcrypt hash. Logging in gives a token (JWT, HS256) that holds the user's id and nothing else; the role is read from the database at every request, so whoever loses it is kept out at once. Wrong username and wrong password look the same from outside, and take as long. | WORKFLOW G4 |
| **Cache** | in the memory of each instance, at most 100,000 values, each with an end. A change drops the value on every instance, through a Redis channel. It is a layer in front of a repository; the service does not know it is there. | CONVENTION §6 |
| **Time** | the process runs in UTC, columns are `TIMESTAMPTZ`; only the scheduler uses `APP_TIMEZONE`. | CONVENTION §10 |
| **Lists** | by page number (with the total) or by cursor (for an endless list). The sizes are kept within bounds in one place. | `core/shared/page` |

## 5. Data

**Postgres holds everything that must not be lost.** The tables are made by the
files in `migrations/`, in the order of their numbers:

| File | Makes |
|---|---|
| `0000_create_update_u_at_function` | the function that keeps `u_at`, shared by every table |
| `0001_create_game_table` | `games` |
| `0002_create_user_table` | `users` |

Every table has `i_at` (inserted), `u_at` (updated, kept by a trigger) and `d_at`
(deleted). A delete sets `d_at` and keeps the row; every read looks only at rows
without it. A rule such as "one live user per username" is a unique index over
those rows, so a deleted row never blocks a new one.

**Redis holds nothing that cannot be lost:** the counters of the rate limiter
(`rate:<address>`) and the channel that keeps the caches in step. No cached value is
stored there.

**Kafka** carries the events. `docs/asyncapi.yaml` is the contract of every topic:
what another service reads to learn what a message holds.

| Topic | Key | Written by | Read by |
|---|---|---|---|
| `game.created` | the game's id | the api, when a game is created | the worker (`gameevents`) |
| `game.created.dlt` | the same | the worker, when it cannot handle one | the job `replay-dead-letters` |

## 6. Configuration and stages

Every setting is an environment variable, read once at start-up. `APP_ENV` names
the **stage** and must be in the environment of the process; on `local` the rest
is also read from the file `.env` (a variable that is already set wins).

| | `local` | `test`, `dev` | `prod` |
|---|---|---|---|
| `.env` is read | yes | no | no |
| log lines | readable text, from `trace` up | JSON, from `info` up | JSON, from `info` up |
| Swagger | on; `APP_ADMIN_TOKEN` may stay empty | on; `APP_ADMIN_TOKEN` is required | off |

All the keys. **Required** means the app does not start without it: a service that
misses an address must not reach somebody else's database by a default.

| Key | Without it | Meaning |
|---|---|---|
| `APP_ENV` | **required** | the stage: `local`, `test`, `dev`, `prod` |
| `APP_NAME` | **required** | the service's name: in the log, in the `source` header of its messages, and the issuer of its tokens (changing it logs everyone out) |
| `APP_PORT` | **required** | the port of the api |
| `APP_LOG_LEVEL` | by stage | `trace`, `debug`, `info`, `warn`, `error` |
| `APP_IS_MASTER` | `false` | this instance runs the scheduled jobs; true for exactly one worker |
| `APP_ADMIN_TOKEN` | **required** on `test`, `dev` | the password of Swagger; its user is `admin` |
| `APP_TIMEZONE` | `Asia/Tehran` | the timezone of the scheduled jobs |
| `DATABASE_1_HOST`, `_PORT`, `_NAME`, `_USER`, `_PASSWORD` | **required** | Postgres |
| `DATABASE_1_SSL` | `false` | encrypt the connection (it does not check the server's certificate) |
| `DATABASE_2_HOST`, `_PORT` | **required** | Redis |
| `DATABASE_2_PASSWORD` | none | |
| `DATABASE_1_TYPE`, `DATABASE_2_TYPE` | `postgres`, `redis` | leave them |
| `HTTP_SERVER_TIMEOUT_READ`, `_WRITE`, `_IDLE` | `10` | seconds |
| `HTTP_SERVER_TIMEOUT_SHUTDOWN` | `10` | seconds the whole shutdown may take, of any program |
| `HTTP_SERVER_SHUTDOWN_DRAIN` | `0` | seconds the server keeps serving after `readyz` says 503; part of the one above, so shorter |
| `HTTP_SERVER_TRUSTED_PROXIES` | none | the networks of the proxies in front of the app: `10.0.0.0/8,172.16.0.0/12`. Without it, all the clients behind a proxy share one rate limit |
| `MQ_1_ADDRESS`, `_PORT` | **required** | Kafka, to send. Its user also needs to read the `.dlt` topics |
| `MQ_2_ADDRESS`, `_PORT`, `_GROUP_ID` | **required** | Kafka, to read. The group id is this service's identity: another service that reads the same topic has its own |
| `MQ_x_USERNAME`, `MQ_x_PASSWORD` | none | the login (SASL/PLAIN); both or neither |
| `MQ_x_SSL` | `false` | encrypt the connection; without it the password can be read on the way |
| `MQ_x_NAME`, `MQ_x_TYPE`, `MQ_1_GROUP_ID` | | leave them: the app looks its connections up by these names |
| `MQ_TOPIC_GAME_CREATED` | `game.created` | one key per topic |
| `JWT_SIGNATURE` | **required** | the secret that signs the tokens, 32 characters or more; changing it logs everyone out |
| `JWT_VALID_DURATION` | `1` | hours a token is good for |
| `JWT_LEEWAY` | `1` | minutes two clocks may differ |
| `FIRST_ADMIN_USERNAME`, `FIRST_ADMIN_PASSWORD` | **required** | the admin made at the first start, with 8 characters or more; later they change nothing |

A value that is not a matter of environment (a timeout, a limit, a TTL) is a
constant in the `const.go` of the package that uses it.

## 7. Deployment

`deployment/docker/Dockerfile` builds one image with the three programs, the
migrations and the HTML templates. It runs as an ordinary user and, unless told
otherwise, starts `./api`.

**Order of a deploy:** run `./migrate` and wait for it to end, then start the new
`./api` and `./worker`. The old copies keep running on the new tables meanwhile, so
**a migration must leave the tables usable by the version before it**: add a column
now, and drop the old one in a later deploy.

**How many of each:**

- api: as many as needed;
- worker: as many as the topics have partitions; more would be idle;
- `APP_IS_MASTER=true`: on one worker only.

**The probes of the api:**

| Probe | Answers 200 | So that |
|---|---|---|
| `/api/startupz` | once every dependency has answered, and for good | a slow start is not taken for a failure |
| `/api/healthz` | while the process answers; it asks no dependency | an outage of the database never restarts the app |
| `/api/readyz` | while every dependency answers; 503 from the start of the shutdown | requests go only where they can be served |

```yaml
# Kubernetes
startupProbe:   {httpGet: {path: /api/startupz, port: http}, periodSeconds: 2, failureThreshold: 30}
livenessProbe:  {httpGet: {path: /api/healthz,  port: http}, periodSeconds: 10}
readinessProbe: {httpGet: {path: /api/readyz,   port: http}, periodSeconds: 5, failureThreshold: 1}
# readiness period (5) <= HTTP_SERVER_SHUTDOWN_DRAIN
#   < HTTP_SERVER_TIMEOUT_SHUTDOWN < terminationGracePeriodSeconds (30)
```

The worker has no port and needs no probe: when it breaks it ends, and is started
again.

**Kafka in production:** create each topic with three replicas and
`min.insync.replicas=2` (with the default of 1, waiting for every replica waits for
one). Create the `<topic>.dlt` of every topic the app reads along with it, and keep
its messages long, 30 days for instance: a message left there is lost when its time
is up.

**The checklist of a first deploy:**

- [ ] every **required** key of §6, with secrets of its own (`JWT_SIGNATURE`,
      `FIRST_ADMIN_PASSWORD`, the passwords of Postgres, Redis and Kafka);
- [ ] `APP_ENV=prod`; `DATABASE_1_SSL` and `MQ_x_SSL` true where the network is
      shared;
- [ ] `HTTP_SERVER_TRUSTED_PROXIES` names the load balancer's network;
- [ ] the three numbers of the shutdown, as in the YAML above;
- [ ] one worker with `APP_IS_MASTER=true`;
- [ ] the topics and their `.dlt`;
- [ ] `/api/metrics` can be reached by Prometheus and not from outside;
- [ ] `alerts.yml` is loaded, and Alertmanager sends its alerts somewhere.

**The local stack** (`deployment/docker/docker-compose.yml`, `make docker-up`) has
all it takes on one machine. Its ports count up from `BASE_PORT` (1000):

| Port | | Port | |
|---|---|---|---|
| +0 | the api, with `make docker-up-app` | +6 | redis-exporter |
| +1 | Postgres | +7 | Kafka |
| +2 | Adminer (see the tables) | +8 | kafka-exporter |
| +3 | postgres-exporter | +9 | Prometheus |
| +4 | Redis | +10 | Grafana |
| +5 | Redis Insight | +11 | Loki |

Prometheus already scrapes the api and the exporters, and has one alert,
`KafkaDeadLetter`: a message could not be handled.

## 8. Decisions

What was decided, why, and what it costs. Change one only knowingly.

| Decision | Why | What it costs |
|---|---|---|
| Everything leaves the core as a use case, even when it only forwards | one way in: nobody has to ask which layer to call, and an entity never becomes part of the API by accident | some one-line functions, and types that look alike |
| An interface belongs to whoever calls it | the caller asks only for what it uses, and a test fakes only that | the same small interface may be written twice |
| `net/http` and no web framework | nothing to learn or upgrade; every Go library fits | binding and validation are ours (`httpreq`, `Validate`) |
| SQL by hand, no ORM | the query in the file is the query that runs | a column is named in several places |
| Three programs, one image | the api scales by traffic and the worker by messages; one build, one version | three processes to run |
| `migrate` is a program of its own, and the others refuse an old database | several copies starting at once never race to migrate | a step before each deploy |
| The app does not start while a dependency is down | a deploy that cannot work is seen at once, and the old copies keep serving | no start-up without the whole stack, locally too |
| Addresses and secrets have no defaults | a forgotten key must not reach, and migrate, another database | more keys to fill in |
| The cache is a layer in front of the repository | the service stays the same with or without it | one more type per cached domain |
| Cached values stay in memory; Redis only says which to drop | a read costs no network | each instance reads once for itself, and one that misses the message is out of date until the value ends |
| A token holds only the user's id | a lost role counts at once | one query for each request to an admin route |
| The shared rate limiter falls back to the local one | Redis being down does not close the API | with Redis down the limit is per instance |
| A message that fails three times is set aside, and replayed by a job | one bad message does not stop the others, and a short outage heals itself | messages may arrive twice, and out of order |
| An event is sent after the change is stored, not in one transaction | simple; no outbox table to run | an event can be lost (§9) |
| A delete keeps the row | it can be undone and traced | every query must say `d_at IS NULL` |
| One tool lints and formats, and the commit hook runs every check | every machine agrees; a broken commit does not happen | a commit takes as long as the tests |

## 9. Known gaps

Known, accepted for now, and not bugs to be found again:

- **Events can be lost.** If Kafka does not take an event after the change was
  stored, the failure is logged and the event is gone. Before another system depends
  on an event, see WORKFLOW F.
- **A message given up on only waits.** After three replays it stays in the `.dlt`
  topic and in the log. Nobody is told but Prometheus, and nothing sends it again by
  hand.
- **A delete sends no event**; only a create does.
- **Of two edits at the same time, the last one wins.** An edit reads the whole entity
  and writes it back, so it undoes what another changed in between. Where that matters,
  see WORKFLOW C.
- **A create does not answer with the id** of what it made.
- **A missing field is not named.** The client gets "invalid request body", and a 4xx is
  not logged.
- **No logout.** A token is good until it expires. Deleting a user does keep them out
  at once.
- **Kafka logins are SASL/PLAIN only**; SCRAM needs another library.
- **Two apps on one Redis** share the rate limiter's counters and the cache's
  channel: give each its own Redis.
- **Text is not limited.** A name may be as long as the body (1 MB), and one with a
  zero character (`\u0000`) is answered with 500.
- **In Swagger**, the Authorize box wants the word `Bearer` before the token.
- **The integration tests** try Postgres only; Redis and Kafka are tested against
  fakes. The example page `/api/web/a` has no test.
- **With `make run`**, when one program ends the other keeps running.
- **The jobs are off locally**: `.env.example` has `APP_IS_MASTER=false`.
- **While a dependency is down**, every `readyz` of the load balancer is a line in
  the error log.
- **Two topic keys with the same name** end the worker at start-up with a panic
  rather than a message about the key.
