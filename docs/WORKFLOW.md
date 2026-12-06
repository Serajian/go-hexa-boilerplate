# Workflow

How to start a project from this boilerplate, and how to add to one without losing
its structure. Each recipe lists every file it touches, in the order to touch them;
the rules behind them are in [CONVENTION.md](CONVENTION.md), and how the parts work
together is in [ARCHITECTURE.md](ARCHITECTURE.md).

- [Where does it go?](#where-does-it-go)
- [A. Start a new project from this boilerplate](#a-start-a-new-project-from-this-boilerplate)
- [B. Add a domain](#b-add-a-domain) · [B2. Delete a domain](#b2-delete-a-domain)
- [C. Add an endpoint](#c-add-an-endpoint) · [C2. A list](#c2-a-list) · [C3. A field of an entity](#c3-a-field-of-an-entity) · [C4. A middleware](#c4-a-middleware)
- [D. Add a migration](#d-add-a-migration)
- [E. Add a config value](#e-add-a-config-value)
- [F. Add a Kafka topic or consumer](#f-add-a-kafka-topic-or-consumer)
- [G. Add a technology](#g-add-a-technology) · [G2. A metric](#g2-a-metric) · [G3. A log line](#g3-a-log-line) · [G4. Open a route only to those who have logged in](#g4-open-a-route-only-to-those-who-have-logged-in) · [G5. Cache a repository read](#g5-cache-a-repository-read)
- [H. Add an API version](#h-add-an-api-version)
- [I. Add a scheduled job](#i-add-a-scheduled-job)
- [J. Call an external HTTP service](#j-call-an-external-http-service)
- [K. Add a program](#k-add-a-program)
- [L. Upgrade Go and the modules](#l-upgrade-go-and-the-modules)
- [Definition of done](#definition-of-done)

---

## Where does it go?

| You have | It goes in | How |
|---|---|---|
| a rule of the business: a check, a calculation, a state that may or may not change | the domain it is about: `entity.go`, `types.go` or `service.go` | CONVENTION §3 |
| a new thing with a life of its own (an order, a customer) | a domain | [B](#b-add-a-domain); one domain or two: CONVENTION §17 |
| something new that clients can do with it | a service method, a use case action, a handler | [C](#c-add-an-endpoint) |
| a list of them | the same, with `page` | [C2](#c2-a-list) |
| something more to know about it | a field, from the table to the API | [C3](#c3-a-field-of-an-entity) |
| an action that needs two domains | a use case that calls both services | CONVENTION §4, §17 |
| an error a client can get | `errors.go` of the domain | CONVENTION §8 |
| something that every request goes through | a middleware | [C4](#c4-a-middleware) |
| a route not everyone may call | the admin group, or a middleware | [G4](#g4-open-a-route-only-to-those-who-have-logged-in) |
| a table, a column, an index | a migration | [D](#d-add-a-migration) |
| a value that differs between environments, or a secret | `internal/config` | [E](#e-add-a-config-value) |
| a value that is the same everywhere (a timeout, a limit) | `const.go` beside the code that uses it | CONVENTION §9 |
| something that happens because something else did; slow work; news for another service | an event, and a consumer of it | [F](#f-add-a-kafka-topic-or-consumer) |
| something that happens at a time | a job | [I](#i-add-a-scheduled-job) |
| a call to another service | a gateway | [J](#j-call-an-external-http-service) |
| a technology the app does not have yet | `internal/infrastructure`, behind a port | [G](#g-add-a-technology) |
| something to count or to time | a metric | [G2](#g2-a-metric) |
| something to write in the log | usually nothing: most is logged already | [G3](#g3-a-log-line) |
| a read that is too slow | an index; after that, a cache | [D](#d-add-a-migration), [G5](#g5-cache-a-repository-read) |
| a change that breaks clients | a new API version | [H](#h-add-an-api-version) |
| code that two places need | depends on what it is | CONVENTION §17, *When two things look alike* |

The order inside a recipe is the same every time, **from the inside out**: the
domain with its test, the driven adapter, the use case with its test, the driving
adapter, the wiring. The middle is written and tested before anything is connected to
it.

---

## A. Start a new project from this boilerplate

A new project is a copy. The steps change the copy's own documents too, so **read them
in the boilerplate**, not in the copy.

What becomes of each part:

| Part | In the new project |
|---|---|
| the layers, `bootstrap`, `config`, `infrastructure`, `errs`, the HTTP and Kafka plumbing, the Makefile, the local stack | stays as it is |
| `boilerplate`, the app domain: probes, metrics, rate limit, traces, dead letters | stays, under the app's name (A2) |
| `user`, with the login and the first admin | stays; registering users and more roles are the project's to add |
| `game`, the example | becomes the first real domain (A5) |
| the HTML page at `/api/web/a` | stays as the example, or goes: `system/web_system.go`, `Pages` in `http.go` and `bootstrap/api.go`, `httpserver.Templates`, `public/`, and its line in the Dockerfile |
| Postgres, Redis, Kafka | all three are needed for the app to start. Taking one out is [recipe G](#g-add-a-technology) backwards |

You need: Go of the version in `go.mod`, Docker with Compose, `make`, `git`, `perl`.

### A1. Copy

```bash
git clone --depth 1 <the boilerplate's repository> payments
cd payments
rm -rf .git && git init -b master && git add -A
```

The history stays behind: the project starts its own.

### A2. Names

Choose two names. **Everything below is one shell session**, since the commands use
them.

```bash
export MODULE=github.com/acme/payments   # the Go module
export APP=payments                      # the app: lowercase letters and digits, nothing else,
                                         # since it is also a Go package; not the name of a domain
```

The module, the names people see, and the app domain:

```bash
git grep -lz github.com/Serajian/go-hexa-boilerplate |
  xargs -0 perl -pi -e 's{github\.com/Serajian/go-hexa-boilerplate}{$ENV{MODULE}}g'

perl -pi -e 's/hexag_bp|\bboiler\b|go-hexa-boilerplate/$ENV{APP}/g; s/\bBOILER\b|\bBoiler\b/\u$ENV{APP}/g;
             s/^APP_NAME=$/APP_NAME=$ENV{APP}/; s/boilerplate_group/$ENV{APP}_group/' \
  Makefile .env.example cmd/api/main.go public/templates/index.html docs/asyncapi.yaml \
  deployment/docker/docker-compose.yml deployment/docker/gen-ports.sh

git ls-files | grep boilerplate | while read -r f; do
  to=${f//boilerplate/$APP}; mkdir -p "$(dirname "$to")" && git mv "$f" "$to"
done
git ls-files -z '*.go' '*.md' | xargs -0 perl -pi -e 's/Boilerplate/\u$ENV{APP}/g;
  s/\bboilerplate(?=[A-Z_`]|\.[A-Z]|"$)/$ENV{APP}/g; s/^package \Kboilerplate$/$ENV{APP}/;
  s{domain/\Kboilerplate\b}{$ENV{APP}}g'
```

Then install the tools and see that everything still holds:

```bash
make at-first                  # golangci-lint, the modules, the git hook
make format && make swag
git add -A && make check       # must be green before going on
```

### A3. Ports

Only when another project on the machine already uses them (1000–1011 and 2010), or
Docker runs without root and refuses ports under 1024:

| Port | Where |
|---|---|
| the first port of the local stack | `BASE_PORT` in the `Makefile`, 4000 for instance |
| Postgres (`BASE_PORT` + 1), Redis (+ 4), Kafka (+ 7) | `.env.example`: `DATABASE_1_PORT`, `DATABASE_2_PORT`, `MQ_1_PORT`, `MQ_2_PORT` |
| Kafka, as other services read it | `docs/asyncapi.yaml`, under `servers` |
| the api | `.env.example`: `APP_PORT`; `deployment/docker/prometheus/prometheus.yml` |

### A4. The first run

```bash
cp .env.example .env
```

Fill in the keys that are empty and required (all the keys: ARCHITECTURE §6):

| Key | Value |
|---|---|
| `JWT_SIGNATURE` | what `openssl rand -base64 48` prints |
| `FIRST_ADMIN_PASSWORD` | 8 characters or more; it logs you in below |

```bash
make docker-up                 # Postgres, Redis, Kafka, Prometheus, …; waits until they are healthy
make run                       # migrates, then runs the api and the worker
```

In another terminal:

```bash
curl -s localhost:2010/api/readyz
curl -s localhost:2010/api/v1/auth/login -d '{"username":"admin","password":"<FIRST_ADMIN_PASSWORD>"}'
curl -s localhost:2010/api/v1/admin/game -H 'Authorization: Bearer <the token of the line above>'
```

The last one answers an empty list. Swagger is at
`http://localhost:2010/api/swagger/index.html`; its user is `admin`, and its password
is `APP_ADMIN_TOKEN`, empty on `local`. When the app does not start, its last line
says why: the table is in ARCHITECTURE §3.1.

### A5. The first domain

Rename the example to the first thing the project is about. Every file, table, topic,
route, test and document that says `game` follows:

```bash
export OLD=game NEW=order      # singular, lowercase letters only
git ls-files | grep "$OLD" | while read -r f; do
  to=${f//$OLD/$NEW}; mkdir -p "$(dirname "$to")" && git mv "$f" "$to"
done
git ls-files -z | xargs -0 perl -pi -e \
  's/$ENV{OLD}/$ENV{NEW}/g; s/\u$ENV{OLD}/\u$ENV{NEW}/g; s/\U$ENV{OLD}/\U$ENV{NEW}/g'
make format && make swag
git add -A && make check
```

The plural is made by adding an `s`: for `category`, go over
`git grep -n -i categorys` by hand. A `.env` that already exists is not in git, so
rename its `MQ_TOPIC_GAME_CREATED` too.

It still holds what a game holds. Make it the real thing:

1. its fields: take out the ones of a game and put in its own, along the files of
   [C3](#c3-a-field-of-an-entity);
2. its rules: `validate` in `entity.go`, the values of `types.go`, the errors of
   `errors.go`, and the tests that describe them in `service_test.go`;
3. its table: edit `migrations/0001_…` itself, since nothing is deployed yet, and
   start over with an empty database (`make reset-docker`);
4. what it does not need (the cache, the event, the feed): delete it the way
   [B](#b-add-a-domain) says under *Take out what it does not have*.

### A6. The documents

| File | Do |
|---|---|
| `README.md` | the project's name and one paragraph about what it does; delete *Start a new project* |
| `CLAUDE.md` | the first paragraph; the project's own rules below the ones there |
| `docs/ARCHITECTURE.md` | a paragraph on what the project is for, the table of the domains in §2, the routes in §3.2 |
| `docs/CONVENTION.md` | nothing: it holds as it is |
| `docs/WORKFLOW.md` | delete section A; its line in the contents too |
| `docs/ROADMAP.md`, `docs/TODO.md` | the project's own |

`git grep -n -i boiler` shows what still speaks of the boilerplate.

### A7. The first commit

```bash
make format && git add -A && make check
git commit -m "chore: start from the boilerplate"     # the hook runs make check again
git remote add origin <the new repository> && git push -u origin master
```

Before the first deploy, go through the checklist of ARCHITECTURE §7.

---

## B. Add a domain

Is it a domain of its own? CONVENTION §17, *One domain or two*. If it is, **copy
`game`** (or whatever A5 made of it) rather than start from empty files: the copy
compiles at once, has its tests, and has the shape everyone knows. The example adds
`league`.

### Copy

```bash
export OLD=game NEW=league
git ls-files internal tests migrations | grep -E "(^|[/_])$OLD" | while read -r f; do
  to=${f//$OLD/$NEW}; mkdir -p "$(dirname "$to")"
  perl -pe 's/(?<![a-z])$ENV{OLD}/$ENV{NEW}/g; s/\u$ENV{OLD}/\u$ENV{NEW}/g' "$f" >"$to"
done
mv migrations/0001_create_league_table.up.sql migrations/0003_create_league_table.up.sql   # the next free number
```

That makes the files of a domain. All of them, from the inside out:

| Layer | File |
|---|---|
| the domain | `internal/core/domain/league/`: `entity.go`, `types.go`, `errors.go`, `port.go`, `service.go`, `service_test.go` |
| the table | `migrations/0003_create_league_table.up.sql` |
| driven adapters | `driven/repository/league_repository.go` (its test: `tests/integration/league_repository_test.go`), `driven/cache/league_cache.go`, `driven/publisher/league_publisher.go` |
| use cases | `internal/usecase/leagueadmin/` (one file per action), `internal/usecase/leagueevents/` |
| HTTP | `driving/http/v1/dto/league_dto.go`, `driving/http/v1/api/league_admin_api.go` |
| Kafka | `driving/messageconsumer/dto/league_dto.go`, `driving/messageconsumer/event/league_event.go` |

### Take out what it does not have

A domain has only what it needs. Delete the files, and what the compiler then
complains about:

| It has no | Delete |
|---|---|
| event that it sends | `league_publisher.go`, `DrivenEventPublisher` and its use in `service.go`; with it goes the next row |
| event that it reads | `leagueevents/`, `league_event.go`, the `dto` of `messageconsumer`, the service method they call (`Announce`) |
| cache | `league_cache.go` |
| endless list | `ListAfter`, `ListLeaguesAfter` and the `/feed` route, from the port to the handler |
| enum | `types.go` |

### Make it its own

Change its fields along the files of [C3](#c3-a-field-of-an-entity), and write its
rules: `validate` in `entity.go`, `errors.go`, and first their tests in
`service_test.go`.

### Wire it

Beside the line of `game`, the same line for `league`:

| File | What |
|---|---|
| `internal/config/env.go` | the key of its topic: `envTopicLeagueCreated` |
| `internal/config/mq_config.go` | `LeagueTopicsConfig`, its field in `TopicsConfig`, its lines in `initTopicsConfig` |
| `internal/adapters/driven/container.go` | `League league.DrivenRepository` in `Repository`, `League league.DrivenEventPublisher` in `Publisher` |
| `internal/adapters/driven/logging/logging.go` | `_ league.DrivenLogger = (*Logger)(nil)` |
| `internal/adapters/driving/container.go` | `LeagueAdmin *leagueadmin.UseCase`, `LeagueEvents *leagueevents.UseCase` |
| `internal/bootstrap/bootstrap.go` | the repository inside its cache in `initDrivenRepositoryAdapters`, the publisher in `initDrivenPublisherAdapters`, the service and its use cases in `initUseCases` |
| `internal/bootstrap/worker.go` | its topics in `messageconsumer.Topics` |
| `internal/adapters/driving/messageconsumer/messageconsumer.go` | a field in `Topics`, a line in `Register` |
| `internal/adapters/driving/http/http.go` | a line in `Register`, under `/api/v1/admin/league` |
| `.env.example`, the `migrate` service of `deployment/docker/docker-compose.yml` | `MQ_TOPIC_LEAGUE_CREATED` |
| `docs/asyncapi.yaml` | its channels and messages |
| `docs/ARCHITECTURE.md` | the domains (§2), the routes (§3.2), the tables and topics (§5), the keys (§6) |

### The tests

- The tests of two domains now declare the same names (`fakeRepo`, `spyProducer`,
  `cup`); the compiler lists them. What is the same for both moves to the folder's
  `helpers_test.go`; what is not gets a name of its own.
- The tests that list everything get the new one: `http/http_test.go` (routes),
  `messageconsumer/messageconsumer_test.go` (topics), `config/config_test.go` (keys).

```bash
make format && make swag && git add -A && make check && make test-integration
```

### B2. Delete a domain

`git ls-files | grep -E '(^|[/_])league'` are its files; delete them, then take out its
lines along the table of *Wire it*, and from the three tests that list everything. The
compiler and `make check` name whatever is left.

- Its **migration** is deleted only before the first deploy. After it, its table is
  dropped by a new migration, one deploy later.
- When it was the last that read a topic, take the consumer out of
  `bootstrap/worker.go` too: with nothing to read, it fails over and over.

---

## C. Add an endpoint

To a domain that exists. The example closes a game: `POST /api/v1/admin/game/{id}/close`.

1. **Domain** — the test in `service_test.go` first, then the method on `Service`,
   with a business verb (`Close`); the rule ("only an active game can be closed") in
   `entity.go` or `service.go`, its error in `errors.go` (`ErrNotActive`, coded
   `game.not_active`). When it needs something new from the database, a method on
   `DrivenRepository` in `port.go`.
2. **Repository** — that method, if there is one, in `game_repository.go` and in
   `game_cache.go`; a test in `tests/integration`.
3. **Use case** — `gameadmin/close.go`: a method `CloseGame`, an input type when it
   takes more than an id; the service method added to the interface in
   `gameadmin.go`. Its test first.
4. **DTO** — in `v1/dto/game_dto.go`, with `Validate()` for a body.
5. **Handler** — in `v1/api/game_admin_api.go`: the use case method added to the
   handler's interface, a method that reads (`httpreq`), calls and answers
   (`httpres`), its Swagger annotations, its line in `RegisterRoutes`. Its test first.
6. `make swag`, then the [definition of done](#definition-of-done). Nothing is wired:
   the handler already is.

For people of another kind (players, not admins): a use case package of their own
(`gameplay`), a handler of their own (`game_player_api.go`), a line for each in the
wiring (CONVENTION §7).

### C2. A list

1. **Domain** — on `DrivenRepository` and on the service,
   `List(ctx, page.Request) (page.Result[*Entity], error)`; for an endless feed,
   `ListAfter(ctx, page.CursorRequest) (page.CursorResult[*Entity], error)`, and
   `ErrInvalidCursor` in `errors.go`. The service passes `req.Normalize()` on.
2. **Repository** — by number, `sqlscan.Page(ctx, db, countQuery, query, req.Size,
   req.Offset(), scan<Entity>, args...)`; by cursor, decode `req.After` into an
   unexported struct (the sort key), call `sqlscan.After`, and encode the last row's
   key as `Next` when there are more rows. The queries have an `ORDER BY` that ends
   with the id, and no `LIMIT` (CONVENTION §6).
3. **Use case and handler**, as in C — `GET /<resource>` reads the page number and
   size with `httpreq.Page` and answers a `dto.Page[T]` (items and `total`);
   `GET /<resource>/feed` reads the cursor and size with `httpreq.Cursor` and answers
   a `dto.Feed[T]` (items and `next`). `dto.All` converts the items.

**A filter** (`?status=ACTIVE`) is a field of a struct the domain declares
(`type Filter struct { Status *StatusType }`), which the list takes beside the page;
the repository turns each field that is set into a condition with an argument (`$1`),
never into text put together.

### C3. A field of an entity

| | Where | What |
|---|---|---|
| 1 | a migration ([D](#d-add-a-migration)) | the column, with a `DEFAULT` when there are rows already: the version before this one inserts without it |
| 2 | `core/domain/game/entity.go` | the field; when it can be changed, the one in `Changes` and its line in `apply`; when it has a rule, a check in `validate`, with its error in `errors.go` and its test |
| 3 | `driven/repository/game_repository.go` | `gameColumns` and `scanGame`, in the same order; the `INSERT`; the `UPDATE` |
| 4 | `usecase/gameadmin` | `Game` and what fills it (`gameadmin.go`), `CreateGameInput`, `UpdateGameInput` |
| 5 | `http/v1/dto/game_dto.go`, `v1/api/game_admin_api.go` | the DTOs, and where the handler converts them. A field that requests **must** have breaks the clients that do not send it: make it optional, or [H](#h-add-an-api-version) |
| 6 | only if others should see it: `driven/publisher/game_publisher.go`, `docs/asyncapi.yaml`, `messageconsumer/dto/game_dto.go`, `usecase/gameevents` | the event |
| 7 | the tests of each | then `make swag`, `make check`, `make test-integration` |

`git grep -n DefaultLeagueID` shows every place one field has.

### C4. A middleware

For what is the same for every request, or every request of a group, and is about the
request rather than the business.

1. `http/middleware/<name>_middleware.go`: a function that returns a `Middleware`. What
   it needs to know of the app it asks a use case, through its own unexported
   interface (`rate_limit_middleware.go` is the example).
2. What it finds out for the handlers goes on the context, in `reqctx`, with a
   `Set<Name>`/`<Name>` pair.
3. Its place in `Register` (`http.go`): in `base` for every route, in `v1` or `admin`
   for a group. The order is a rule (CONVENTION §5).
4. A test with `httptest`, next to it.

---

## D. Add a migration

1. The next number in `migrations/`: `<NNNN>_<verb>_<object>.up.sql`. There is no
   `.down.sql`: a change is undone by a new migration.
2. Tables in plural snake_case, with `i_at`, `u_at`, `d_at`; times as `TIMESTAMPTZ`,
   ids as `BIGINT GENERATED ALWAYS AS IDENTITY`, strings as `TEXT`; a unique rule as a
   partial unique index `WHERE d_at IS NULL`; a `BEFORE UPDATE` trigger that calls
   `update_u_at_column()`; the domain's enum types in the same file.
   `0001_create_game_table.up.sql` has all of it.
3. It leaves the tables usable by the version of the app before it, which still runs
   while it is deployed:

   | Change | How |
   |---|---|
   | add a column | with a `DEFAULT`, or allowed to be `NULL` |
   | drop a column | first a version that no longer uses it, then the migration in the next deploy |
   | rename a column | add the new one; a version that writes both; a version that reads the new one; drop the old one |
   | add a rule (`NOT NULL`, `UNIQUE`) | first a version that keeps it and a migration that repairs the rows; then the rule |
   | an index on a large table | `CREATE INDEX CONCURRENTLY`, alone in its file |

4. `make migrate` applies it to the local database (`make run` does so first);
   `make test-integration` tries all of them on an empty one.
5. **Once the project is deployed, a migration that was merged is never edited.**
   Before that, fix the file itself and start over with `make reset-docker`.

---

## E. Add a config value

From the environment:

1. The name of the key in `internal/config/env.go`:
   `env<Area><Name> string = "<AREA>_<NAME>"`.
2. A field in `internal/config/<area>_config.go`, read in `init<Area>Config(e)` with
   the helper that fits (`e.required`, `e.str`, `e.int`, `e.bool`, …: the table in
   CONVENTION §9). An address or a secret is `required`. A rule about several keys, or
   about the stage, goes in `validate`. A case in `config_test.go`.
   A new area is a file of its own, with its field in `Config` and its line in `load`.
3. Bootstrap passes it to the constructor that needs it (`cfg.<Area>.<Field>`);
   nothing else reads config.
4. The key in `.env.example` with an example value, in the table of ARCHITECTURE §6,
   and, when the containers need it, in the `migrate` service of
   `deployment/docker/docker-compose.yml`, which the api and the worker share.

Fixed in code: a constant in the `const.go` of the package that uses it, never in
`internal/config`.

---

## F. Add a Kafka topic or consumer

### The topic

Named once and described once:

- **config**: a key per topic, named after its event (`MQ_TOPIC_GAME_CREATED`, by
  default `game.created`), read in `internal/config/mq_config.go` into its domain's
  group of `TopicsConfig` (`Topics.Game.Created`); in `.env.example` and the compose
  file's `migrate` service as well. Bootstrap hands the group to the publisher and to
  the consumer whole;
- **contract**: a channel in `docs/asyncapi.yaml`, with the schema of its message. It
  is what a consumer, here or in another service, reads to learn the topic.

### Sending

`game.created` is the worked example:

1. **Port** — a method per business event on the domain's `DrivenEventPublisher`
   (`GameCreated(ctx, *Entity) error`); the service calls it after the change is
   stored.
2. **Publisher** — `driven/publisher/<domain>_publisher.go`: the topic is a field of
   its topics struct (`GameTopics{Created}`, the mirror of config's
   `TopicsConfig.Game`, so a new event adds a field to both and no constructor
   argument). An unexported struct matches the AsyncAPI schema: the whole entity, not
   only what changed, with fields that are only ever added. The key of the message is
   the entity's id, so the events of one entity stay in order.
3. A test of the publisher with the spy producer; the service's test says when the
   event is sent.

Storing and sending are two steps, not one transaction: when the sending fails it is
logged, and the event is lost. When consumers must never miss one, write the event to
an outbox table in the transaction that stores the change, and let a job publish it.

### Receiving

The example reads `game.created` back:

1. **Use case** — a capability that reacts to the event (`internal/usecase/gameevents`,
   `OnCreated(ctx, GameCreatedInput)`) and calls a domain service. **It must be safe to
   repeat**: a message can arrive twice, and late. Either the effect is the same the
   second time (set a status, write the same row), or the service checks first whether
   it has happened.
2. **Message** — its type in `driving/messageconsumer/dto/` (`dto.GameMessage`), with
   the fields this app needs of the AsyncAPI schema.
3. **Handler** — in `messageconsumer/event/<domain>_event.go`: the topic as a field of
   `GameTopics`, a line in `RegisterRoutes`, and the function that decodes the message
   and calls the use case through the handler's own interface. The first handler of a
   domain also needs its group in `Topics` and a line in `Register`
   (`messageconsumer.go`), and its topics in `bootstrap/worker.go`. The consumer
   subscribes by itself to what is registered.
4. **Contract** — a `receive` operation in `docs/asyncapi.yaml`, and a channel for its
   dead-letter topic, `<topic>.dlt`. In production both topics are created before the
   deploy (ARCHITECTURE §7). Retries, dead letters, their replay and the alert cover
   the new topic without any code.

A function that returns an error says "try again"; one that returns nil says "done". A
message that makes no sense and never will is still an error: it ends in the `.dlt`
topic, where someone can see it.

---

## G. Add a technology

A database, a cache, a queue, an object store, a limiter: anything new. The example is
an object store that `game` keeps files in.

1. **Infrastructure** — `internal/infrastructure/<tech>/`: the client, its fixed values
   in `const.go`. It exports concrete types and declares no interface (CONVENTION §2).
   What comes from the environment is in `internal/config/<tech>_config.go`
   ([E](#e-add-a-config-value)). When something has to be opened and closed,
   `internal/infrastructure/registry/<tech>_registry.go` does so, and refuses to open
   what does not answer.
2. **Port** — in the domain's `port.go`, named after what the domain needs and not after
   the technology: `DrivenFileStore`, not `DrivenS3`.
3. **Driven adapter** — `internal/adapters/driven/<kind>/<domain>_<kind>.go`. It
   receives the registry, turns the technology's errors into the domain's, and ends
   with the `var _` check. A field in `internal/adapters/driven/container.go`.
4. **Service and use case** — the service takes the port in `NewService`; its tests use
   a fake. The use case calls the service ([C](#c-add-an-endpoint)).
5. **Bootstrap** — in `initialize`: the registry, then the adapter; the port is passed
   to the service in `initUseCases`. What has to be released is added to `closers`. A
   technology only one program needs is built in that program's file.
6. **Health** — when the app cannot work without it, a `DrivenHealthChecker` that asks
   it something harmless, so `readyz` knows (CONVENTION §6).
7. **Local stack** — a service in `docker-compose.yml`, with a port in `gen-ports.sh`.

A technology that calls the app (a gRPC server, a websocket) is the same with the
arrows turned round: the server in infrastructure, a package in
`internal/adapters/driving` that registers its handlers and calls use cases, and a
component in the program that runs it.

**Taking one out** is the list backwards, from the local stack to the port. The
compiler names what is left.

### G2. A metric

1. **Port** — a method in the domain's `DrivenMetricCollector` (`port.go`), named after
   what is counted (`OrderPlaced(channel string)`), not after Prometheus.
2. **Service and use case** — a service method calls it; the use case calls the service
   where the event happens.
3. **Collector** — `driven/collector/<domain>_collector.go` defines the metric in its
   constructor (`r.MustCounter("app_orders_placed_total", "…", "channel")`), keeps it
   as a field and implements the port. Its test scrapes the registry's `Handler()` and
   looks for the line.
4. **Bootstrap** — `app.metrics` to the collector, the collector to the service.

A label has few values: a route or a kind, never an id or a URL. Only the api is
scraped, so a metric counted by the worker is seen by no one yet.

### G3. A log line

- **A failure that is returned as an error**: return it (`ErrInternal.Wrap(err)`) and log
  nothing. `middleware.FailureLog` logs every 5xx once, with its cause.
- **A failure that is not returned** (something in the background, a write that may
  fail): the client or adapter takes `*logger.Logger` in its constructor and logs it
  where it happens.
- **A business event** of a domain: `DrivenLogger` (`Info`, `Error`) in its `port.go`,
  taken in `NewService` and called by the service; a line
  `_ <domain>.DrivenLogger = (*Logger)(nil)` in `driven/logging/logging.go`; bootstrap
  passes `logging.New(app.log)`. Test it with a spy.
- Driving adapters and use cases never log.

### G4. Open a route only to those who have logged in

`POST /api/v1/auth/login` gives a token, and a request shows it as
`Authorization: Bearer <token>`. `middleware.AdminOnly` asks the `auth` use case,
which asks `user.Service.AuthorizeAdmin`, whether it is an admin's: 401 when it is
nobody's, 403 when it is another user's. The token holds only the user's id; the role
is read from the database every time.

- **A route for admins** — register it in `http.go` under `/api/v1/admin/<resource>`
  with the `admin` middleware. Its handlers are annotated with `@Security BearerAuth`,
  `@Failure 401` and `@Failure 403`.
- **A route for every user** — a method `Authenticate` beside `AuthorizeAdmin`, in the
  service and in the use case, which returns the use case's own `Principal` type; a
  middleware that keeps it with `reqctx.SetUser`. The handlers read `reqctx.User(ctx)`
  and pass the user's id in the input of the use case, never through the context.
- **Another role** — a value in the `user` domain's `types.go` and in a migration, and a
  method beside `AuthorizeAdmin` that says what it may do.
- **"Only their own"** (a user sees only their orders) is a rule of the business: the
  user's id goes into the use case's input, and the domain decides.

### G5. Cache a repository read

The cache is a layer between the service and the repository; `cache/game_cache.go` is
the example. The service does not know that it is there.

1. `driven/cache/<domain>_cache.go`: `<Domain>Cache` holds
   `next <domain>.DrivenRepository` and `cache *cacher.Cache` (from
   `CacheRegistry.Cache()`), and implements every method of the port, ending with the
   `var _` check.
2. A read that is cached: `cacher.Read(ctx, c.cache, key, cacher.<Tier>TTL, func() (*<domain>.Entity, error) { … })`,
   where the function asks `c.next`. The key is `CACHE:<domain>:<query>:<id>`.
3. A write: ask `c.next`, then `c.cache.Invalidate(ctx, key)`; every instance drops the
   key. Any other method only asks `c.next`.
4. An edit must not begin from the cache: the port has a `ReadForEdit`, which the cache
   passes on, and the service's `EditByID` calls it.
5. Bootstrap, in `initDrivenRepositoryAdapters`: the repository goes into the cache and
   the cache into the container. Nothing else changes.

---

## H. Add an API version

When a change would break clients: a field removed or renamed, a new field that
requests must have, a changed meaning. Adding a route or a field to an answer breaks
nobody.

1. `cp -r internal/adapters/driving/http/v1 internal/adapters/driving/http/v2`, and in
   `v2/` the import paths (`/v1/dto` → `/v2/dto`).
2. Change in `v2/` only what breaks; `v1/` is not touched. Use cases have no versions:
   the two convert the same types differently.
3. `http.go`: import the two as `apiv1` and `apiv2`, and register `apiv2`'s handlers
   under `/api/v2`, with the same middleware.
4. The `@Router` paths of `v2` begin with `/v2/`; `make swag`.
5. Delete `v1/` only when no client calls it.

---

## I. Add a scheduled job

1. The work is a use case action ([C](#c-add-an-endpoint), without the handler). It is
   safe to repeat, and ends within 2 minutes, or is done in parts.
2. `internal/adapters/driving/jobs/jobs.go`:
   - an interface with the use case method, its value in `Jobs` and in `New`;
   - a line in `Register`, with `r.Every`, `r.DailyAt`, `r.WeeklyAt` or `r.Cron`, and
     `j.traced(…)` around the function. A method of the scheduler that the package does
     not use yet is added to `registrar`.
3. A test in `jobs_test.go`, with the spy registrar and a spy of the use case.
4. `internal/bootstrap/worker.go`: the use case, passed to `jobs.New`.

Jobs run only where `APP_IS_MASTER=true`; `.env.example` has it off.

---

## J. Call an external HTTP service

1. **Config** ([E](#e-add-a-config-value)) — the service's address, and its key if it has
   one, in `internal/config/<service>_config.go`.
2. **Port** — in the domain that needs the call, `port.go`:
   `type Driven<Service> interface { … }`, in the domain's own words, and what may go
   wrong in `errors.go` (`ErrUnavailable`, …).
3. **Gateway** — `internal/adapters/driven/gateway/<service>_gateway.go` holds an
   `*httpclient.Client`. Each method calls `Do`, turns the status into the domain's
   errors, and decodes the body into an unexported struct before it builds the entity
   (CONVENTION §6). It ends with `var _ <domain>.Driven<Service> = (*<Service>Gateway)(nil)`.
4. **Test** — against `httptest.NewTLSServer`, with the answers that go wrong too: error
   statuses, a broken body, a slow server.
5. **Wiring** — a `Gateway` struct in `driven/container.go`; in `bootstrap.go`,
   `httpclient.New(cfg.<Service>.BaseURL, headers)`, then the gateway, then the service
   that takes it.

---

## K. Add a program

When something has to be started, scaled or stopped apart from the rest: a second kind
of worker, an import that runs once and ends.

1. `cmd/<name>/main.go`: one line, `os.Exit(bootstrap.<Name>())`.
2. `internal/bootstrap/<name>.go`: `<Name>() int` returns `start("<name>", run<Name>)`.
   `run<Name>` calls `initialize` for what the programs share, and then
   - `app.run(ctx, component{…})` when it runs until it is told to stop (`worker.go` is
     the example);
   - its use case and `app.close(ctx)` when it does one thing and ends.

   One that needs little opens only that (`migrate.go` is the example).
3. Nothing in the Dockerfile and in `make build`: both build every `cmd/`. A target in
   the `Makefile` to run it, a service in `docker-compose.yml`, and a row in the table of
   programs in ARCHITECTURE §3 and CONVENTION §7.

---

## L. Upgrade Go and the modules

1. `go get -u ./... && go mod tidy` for the modules. For Go itself, the `go` line of
   `go.mod` and the `golang` image of `deployment/docker/Dockerfile`, to the same
   version.
2. golangci-lint: `GOLANGCI_LINT_VERSION` in the `Makefile`, then `make setup-dev`.
3. `make check`, `make vuln`, `make test-integration`, and `make docker-up-app` to see it
   run.

---

## Definition of done

- `make check` is green (format, `go.mod`, build, lint, unit tests); the pre-commit hook
  runs it.
- `make test-integration` is green, when SQL changed.
- `make swag` was run, when the annotations of a handler changed, and its result is in
  the commit.
- `.env.example`, `docs/asyncapi.yaml`, `ARCHITECTURE.md`, `CONVENTION.md` and this file
  still say what the code does.
- The list *Before a change is merged* of CONVENTION §17.
