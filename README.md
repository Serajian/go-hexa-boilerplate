# Go hexagonal boilerplate

<!-- START_HERE -->
> **Starting a new project? Begin by reading [START_HERE.md](START_HERE.md)**, before the
> rest of this page and before any code. It says where to begin, what to change and what
> to leave alone, and in what order. The same goes for an agent: it is the first file to
> read.
<!-- END_START_HERE -->

A Go service built on hexagonal architecture (ports & adapters), and the starting
point of new ones: a project begins as a copy of it and keeps its structure.

What it has, working and tested:

- **an HTTP API** on `net/http`: versions, login, an admin area, a rate limit, lists by
  page and by cursor, Swagger;
- **Postgres** with migrations, **Redis**, an in-memory **cache** that all the instances
  keep in step;
- **Kafka**: events sent and read, retries, dead letters and their replay;
- **scheduled jobs**;
- **operation**: probes, metrics, structured logs, trace ids, a clean shutdown, one image;
- a worked example of all of it, the domain `game`.

## Run it

You need Go (the version is in `go.mod`), Docker with Compose, and `make`.

```bash
make at-first            # once: golangci-lint, the modules, the git hook
cp .env.example .env
```

Fill in the keys of `.env` that are empty and required; the app names the ones it
misses and does not start without them:

| Key | Value |
|---|---|
| `APP_NAME` | the `APP_NAME` of the `Makefile` |
| `JWT_SIGNATURE` | what `openssl rand -base64 48` prints |
| `FIRST_ADMIN_PASSWORD` | 8 characters or more |

```bash
make docker-up           # Postgres, Redis, Kafka, Prometheus, Grafana, …
make run                 # migrates, then runs the api and the worker
```

Try it from another terminal:

```bash
curl -s localhost:2010/api/readyz

curl -s localhost:2010/api/v1/auth/login -d '{"username":"admin","password":"<FIRST_ADMIN_PASSWORD>"}'
export TOKEN=<the token it answered>

curl -s localhost:2010/api/v1/admin/game -H "Authorization: Bearer $TOKEN" -d '{"name":"cup",
  "default_league_id":1,"start_date":"2026-01-01T00:00:00Z","end_date":"2026-02-01T00:00:00Z","status":"ACTIVE"}'
curl -s localhost:2010/api/v1/admin/game -H "Authorization: Bearer $TOKEN"
```

| | Where | Login |
|---|---|---|
| Swagger | http://localhost:2010/api/swagger/index.html | `admin`, `APP_ADMIN_TOKEN` (empty) |
| Adminer (the tables) | http://localhost:1002 | `admin`, `admin` |
| Redis Insight | http://localhost:1005 | |
| Prometheus | http://localhost:1009 | |
| Grafana | http://localhost:1010; for the logs add Loki as a data source, `http://loki:3100` | `admin`, `admin` |

`make docker-up-app` runs the app in containers too, on port 1000.

## The documents

| To learn | Read |
|---|---|
| how it is built and what happens when it runs; all the settings; how it is deployed | [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) |
| the rules: layers, names, errors, tests, commits; how the structure is kept as the app grows | [docs/CONVENTION.md](docs/CONVENTION.md) |
| where something goes, and the steps for adding it | [docs/WORKFLOW.md](docs/WORKFLOW.md) |
| the HTTP API | Swagger, above |
| the Kafka topics and their messages | [docs/asyncapi.yaml](docs/asyncapi.yaml) |
| what is planned and pending | [docs/ROADMAP.md](docs/ROADMAP.md), [docs/TODO.md](docs/TODO.md) |

New here: ARCHITECTURE §1 and §2, then follow one request through the files with the
table at the end of §2, then CONVENTION §1 to §4.

## The layout

```
cmd/                      the programs: api (HTTP), worker (Kafka, jobs), migrate (tables)
internal/
  core/domain/<domain>/   the business: entities, rules, errors, ports
  usecase/<capability>/   what the outside can ask of the app
  adapters/driving/       what calls the app: http, messageconsumer, jobs
  adapters/driven/        what the app calls: repository, cache, publisher, …
  infrastructure/         the technologies: database, messaging, httpserver, …
  bootstrap/              builds it all and connects it
  config/                 reads the environment
  errs/                   the one error type
migrations/               the tables
tests/integration/        the tests that need a real Postgres
deployment/docker/        the image and the local stack
docs/                     the documents
```

## The commands

`make help` lists them all. The ones of every day:

| Command | Does |
|---|---|
| `make run` | migrates, then runs the api and the worker; alone: `make run-api`, `make run-worker` |
| `make format` | formats the code and tidies `go.mod` |
| `make check` | everything a commit must pass; the git hook runs it |
| `make test-integration` | tries the SQL on a throwaway Postgres |
| `make swag` | writes the Swagger documentation from the annotations |
| `make vuln` | looks for known vulnerabilities |
| `make docker-up`, `make docker-down` | starts and stops the local stack |
| `make reset-docker` | **deletes the data** of the local stack and starts it again |

## When something does not work

| | |
|---|---|
| the app ends as it starts | its last line says why; the table is in ARCHITECTURE §3.1 |
| `port is already allocated` in `make docker-up` | another project uses it: another `BASE_PORT` in the `Makefile`, 4000 for instance, and the ports in `.env` (Postgres + 1, Redis + 4, Kafka + 7) |
| `401` | the token is missing, or an hour old: log in again |
| `429` | more than 2 requests a second |
| a job does not run | `APP_IS_MASTER=true` in `.env` |
| an event is not read | is the worker running? Its log says why a message failed; one that failed three times is in `<topic>.dlt` |
| `make check` says not formatted | `make format`, then stage |
| the commit is refused | a Go file is not staged, or `make check` is not green |
