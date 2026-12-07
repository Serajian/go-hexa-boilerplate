# CLAUDE.md

<!-- START_HERE -->
> **While [START_HERE.md](START_HERE.md) is here, read it before anything else**: this
> project has just been copied from the boilerplate, and that file says how to begin. Only
> in the boilerplate itself (`git remote get-url origin` ends in
> `Serajian/go-hexa-boilerplate.git`) it is ignored, unless the user wants to start a
> new project.
<!-- END_START_HERE -->

Go service built on hexagonal architecture (ports & adapters). This repository is
also a **boilerplate**: new projects start as a copy of it and keep its structure.

## Read before working

- [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) — how the service is built and runs:
  layers, start-up, request and message flow, cross-cutting concerns, decisions,
  known gaps. Read it first.
- [docs/CONVENTION.md](docs/CONVENTION.md) — layers, import rules, naming, errors,
  tests, commits and branches. Every rule there is binding. §17 is how the
  structure is kept while the app grows: read it before making an exception.
- [docs/WORKFLOW.md](docs/WORKFLOW.md) — *Where does it go?*, a table of what goes
  where, and a step-by-step recipe for everything in it: a domain, an endpoint, a
  field, a migration, a config value, a Kafka topic, a job. **Follow the recipe; copy
  the shape of `game`, never invent one.**
- [docs/ROADMAP.md](docs/ROADMAP.md) and [docs/TODO.md](docs/TODO.md) — what is
  planned and what is pending.

## Map

```
cmd/               the three programs, one main.go each: api (HTTP; Swagger metadata),
                   worker (Kafka messages, scheduled jobs), migrate (database tables)
internal/bootstrap/ wiring: what the api and the worker share (bootstrap.go), each
                   program's own part (api.go, worker.go, migrate.go), how every
                   program starts (process.go) and stops (lifecycle.go)
migrations/        SQL migrations (golang-migrate)
internal/config/   every value read from the environment, one <area>_config.go per area
internal/infrastructure/  technical clients (postgres, redis, kafka, cache, http router,
                   rate limiter, scheduler, outbound HTTP, jwt, password, logger,
                   traceid, metrics); each keeps its fixed
                   values in its own const.go
  registry/        owns the clients' lifecycle; adapters receive registries
internal/core/     domain: entities, driven ports, services — no framework, no infrastructure
internal/usecase/  one package per capability; the only way out of the core
internal/adapters/
  driving/         inbound: http (net/http only) — versioned handlers and dto under http/v<n>/,
                   middleware, httpreq (reads requests), httpres (answers them),
                   reqctx (request-scoped values); message consumer; scheduled jobs
  driven/          outbound: repository, cache (a layer in front of a repository),
                   publisher, collector, limiter, hasher, token, gateway, logging
internal/errs/     the one error type of internal/ (kind, code, message, cause)
tests/integration/ the repositories and migrations, on a real Postgres
pkg/               reusable helpers that import nothing from internal/ (made when needed)
deployment/docker/ local stack (postgres, redis, kafka KRaft, prometheus, ...) and the Dockerfile
docs/              architecture, conventions, workflow, roadmap; asyncapi.yaml (the Kafka
                   contract); generated swagger
```

## Hard rules

- `internal/core` imports only the standard library, `internal/errs` and its own
  `shared`. Never an HTTP router, sql, redis, kafka, `config`, `infrastructure`, any
  adapter or another domain.
- **An interface is declared by its consumer, never by its implementer.** Driven
  ports (`DrivenRepository`, `DrivenEventPublisher`, …) live in the domain because the
  service consumes them. A domain declares **no** interface for its own service.
  A use case declares the interfaces of the services it calls; a handler declares
  the interface of the use case methods it calls. See CONVENTION §2.
- **Driving adapters use nothing from the core but use cases**
  (`internal/usecase/<capability>`). They never import `internal/core`; domain
  entities never reach them — use cases have their own input/output types. See
  CONVENTION §4.
- **Every technology takes one path:** implemented in `internal/infrastructure`,
  used only by a driven adapter that implements a domain's driven port, reached
  through the domain service and a use case, called by a driving adapter.
  Middleware included: it calls its own use case. Driving adapters, use cases and
  the core never import `internal/infrastructure`. See CONVENTION §1.
- **All business logic of a domain lives in its own package**, independent of
  every other package — never in handlers, DTOs, repositories, SQL or another
  domain.
- A domain package's shared files are `entity.go`, `port.go` (driven ports only),
  `service.go`, `errors.go`, optionally `types.go`. A domain may add its own file
  for business logic that fits none of them (named after the concept, never
  `utils.go`); prefer the shared files when it fits. See CONVENTION §3.
- `internal/core/shared` exists only to avoid duplication between domains: it
  holds what two or more domains need in the same form, nothing used by one
  domain only, and imports nothing but the standard library.
- **Config:** a value that comes from the environment is read only in
  `internal/config`, once, by `bootstrap` calling `config.Load()` as a program
  starts (no `init()`, no global); bootstrap passes each value to the constructor
  that needs it. A value that does not parse fails the start-up. A fixed value (tuning, keys, defaults)
  lives in a `const.go` beside the package that uses it. Driving adapters and
  `pkg/` never import `internal/config`. See CONVENTION §9.
- Every driven adapter carries a compile-time check:
  `var _ game.DrivenRepository = (*GameRepository)(nil)`.
- Wiring happens only in `internal/bootstrap` and the two containers
  (`internal/adapters/driving/container.go`, `internal/adapters/driven/container.go`).
- Every error under `internal/` is an `internal/errs` value: sentinels per domain
  coded `<domain>.<name>`, causes attached with `Wrap`, matched with `errors.Is`.
  Handlers answer only through `internal/adapters/driving/http/httpres`; a cause
  is logged, never sent to a client. See CONVENTION §8.
- Generated files (`docs/docs.go`, `docs/swagger.*`) are regenerated with
  `make swag`, never hand-edited.
- Everything written into the repository — code, comments, docs, commit
  messages — is in **English**.

## Commands

| Purpose | Command |
|---|---|
| first-time setup (tools, deps, git hook) | `make at-first` |
| local stack | `make docker-up` / `make docker-down` (`make docker-up-app` adds the app) |
| run (migrate, then the api and the worker) | `make run`; one of them: `make run-api` / `make run-worker` |
| build | `make build` (or `go build ./...`) |
| format (writes) | `make format` |
| lint | `make lint` |
| unit tests | `make test-unit` |
| the SQL, on a throwaway Postgres (needs Docker) | `make test-integration` |
| swagger | `make swag` |
| migrations | `make migrate`; the api and the worker refuse to start without them |
| every commit check (format, go.mod, build, lint, tests; never writes) | `make check` |
| format, then check | `make precommit` |
| known vulnerabilities (needs the network) | `make vuln` |

A change is done only when `make check` is green, `make swag` was run if a handler's
annotations changed, and `make test-integration` is green if SQL changed. The
pre-commit hook runs `make check` and refuses a commit while Go files have unstaged
changes: format, then stage, then commit.
