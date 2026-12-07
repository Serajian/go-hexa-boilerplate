# Start here

For whoever starts a new project from this boilerplate, an agent above all: where to
begin, what to change, what to leave alone, and in what order. **Read it to the end
before you change anything.** The last step deletes it.

It does not say how to work with the user: step by step or all in one go, what to ask,
when to commit, when to push. The user says that, and what the user says comes before
this file.

- [Where you are](#where-you-are)
- [Progress](#progress)
- [What changes and what does not](#what-changes-and-what-does-not)
- [What goes wrong most often](#what-goes-wrong-most-often)
- Steps: [1. Understand the structure](#1-understand-the-structure) ·
  [2. Know what to build](#2-know-what-to-build) · [3. Names](#3-names) ·
  [4. Settings and the first run](#4-settings-and-the-first-run) ·
  [5. The first domain](#5-the-first-domain) · [6. The documents](#6-the-documents) ·
  [7. The end](#7-the-end)

## Where you are

`git remote get-url origin` tells:

| It prints | You are in | So |
|---|---|---|
| the project's own repository, or an error, since there is none | a copy | go on with *Progress* |
| `…/go-hexa-boilerplate.git`, and the user wants a new project | the boilerplate | leave this folder alone: make a copy, below, and go on there |
| `…/go-hexa-boilerplate.git`, and the user wants something else | the boilerplate | this file is not for you now |

A copy is a clone without its history:

```bash
git clone --depth 1 "file://$PWD" ../payments      # or the address of the boilerplate's repository
cd ../payments && rm -rf .git && git init -b master && git add -A
```

`rm -rf .git` is for the folder the line above it made, and for no other. A copy that is
not a git repository yet needs only `git init -b master && git add -A`: the commands
below ask git for the files.

You need Go (the version in `go.mod`), Docker with Compose, `make`, `git` and `perl`.

## Progress

Tick a box when its step is done. A session may end half-way; the next one goes on at
the first empty box.

- [ ] 1. Understand the structure
- [ ] 2. Know what to build: the plan is in `docs/ROADMAP.md`
- [ ] 3. Names: `make check` is green
- [ ] 4. Settings and the first run: the app answers
- [ ] 5. The first domain: `make check` and `make test-integration` are green
- [ ] 6. The documents
- [ ] 7. The end: this file is gone

## What changes and what does not

| Part | In the new project |
|---|---|
| the layers, what may import what, the names of files, every rule of `docs/CONVENTION.md` | **stays**: it is what the boilerplate is for |
| `bootstrap`, `config`, `errs`, `infrastructure`, the HTTP and Kafka plumbing, the Makefile, the linter, the git hook, the local stack | **stays**; the project adds its lines to it. Only while no domain sends or reads events, a part of Kafka's goes (WORKFLOW B2) |
| `user`, with the login and the first admin | **stays**; registering users, and roles besides the admin's, are the project's to add (WORKFLOW G4) |
| the Go module, the app's name, the app domain `boilerplate` | **is renamed**, step 3 |
| the ports, `.env` | **is set**, step 4 |
| `game`, the example | **becomes the first domain**, step 5 |
| the documents, where they speak of the boilerplate | **is rewritten**, step 6 |
| the HTML page at `/api/web/a` | **stays** as the example, or goes: `system/web_system.go`, `Pages` in `http.go` and `bootstrap/api.go`, `httpserver.Templates`, `public/` and its line in the Dockerfile |
| Postgres, Redis, Kafka | **stays**: the app does not start without all three. Taking one out is WORKFLOW G backwards |

## What goes wrong most often

| It is tempting to | Here |
|---|---|
| write a feature in the shape you know from elsewhere | copy the shape of `game`, file by file |
| bring a library along (a web framework, an ORM, a DI container, a mocking library) | the standard library and what is in `go.mod`; a new one only when the project needs what it does |
| build for later: an outbox, a generic repository, an option nobody asked for | only what the document or the user asks for |
| declare an interface beside the struct that implements it | it is declared by whoever calls it (CONVENTION §2) |
| call a service or a repository from a handler | a use case, always (CONVENTION §4) |
| put something every domain could use in the first domain's files | a shared place (CONVENTION §17) |
| put a rule of the business in a handler, a DTO or SQL | the domain (CONVENTION §3) |
| put a cache or a retry inside a service | a layer in front of the port (WORKFLOW G5) |
| let the app start while Redis or Kafka is down, or a key is missing | it must not; that is on purpose |
| add a migration that repairs the one before it | nothing is deployed yet: edit the migration itself (CONVENTION §10) |
| edit `docs/swagger.*` or `docs/docs.go` | `make swag` |
| commit with `--no-verify` | make the check green |

On the machine: other projects' containers and data are not yours; `.env` is never
committed; `make reset-docker` and `make del-volumes` delete the data of this project's
local stack.

---

## 1. Understand the structure

Read, in this order:

| What | To know |
|---|---|
| `CLAUDE.md` | the hard rules, the map of the folders, the commands |
| `docs/ARCHITECTURE.md` §1 to §3 | the parts, and what happens when they run |
| every file of the table *One request through the files* (end of ARCHITECTURE §2), and its test | what the code of a feature looks like |
| `docs/CONVENTION.md` §1 to §8, and §17 | the rules, and what to do when one seems to be in the way |
| `docs/WORKFLOW.md`, *Where does it go?* and B | how something is added |

The rest is read when it is needed. Then tell the user, in their language and in a few lines, what this is, what it already
has, what you are going to do, and what you still need from them (step 2).

## 2. Know what to build

### What you need to know

Take it from what the user gave you, a document or a message; what is not there, from
the default. Ask only for what neither has, and all of it at once.

| | When nobody says |
|---|---|
| what the app does, and for whom | ask |
| its name: lowercase letters and digits, and not the name of one of its domains | the name of the folder, without what does not fit |
| its Go module | the address of `origin`, as `github.com/acme/payments`; without one, ask |
| its first domain: name, fields, rules | the first item of the plan, below; without a document, ask |
| the timezone of its scheduled jobs | `Asia/Tehran` |
| its ports | the ones it has, if they are free (step 4) |

### From a document to a plan

| In the document | In the app | How |
|---|---|---|
| a thing that is made, changes and ends (an order, a customer) | a domain | WORKFLOW B; one domain or two: CONVENTION §17 |
| what is known about it | fields of its entity | WORKFLOW C3 |
| the states it goes through | a type in `types.go`; which may follow which, in `entity.go` | CONVENTION §3 |
| "must", "only if", "at most", "never" | a rule in that domain, with a test, and an error with a code | CONVENTION §3, §8 |
| what somebody does ("a customer cancels an order") | a use case action, and an endpoint | WORKFLOW C |
| who does it (an admin, a customer, another system) | a use case package and a handler for each; who may call it | CONVENTION §4, WORKFLOW G4 |
| an action on several things ("placing an order takes from the stock") | one use case that calls several services. If they must change in one transaction, they are one domain | CONVENTION §6, §17 |
| "when … happens, then …"; slow work; something another system wants to know | an event, and whoever reads it | WORKFLOW F |
| "every night", "after three days" | a job | WORKFLOW I |
| another system (a bank, an SMS provider) | a gateway | WORKFLOW J |
| a list, a search, a report | a list of the domain it is about | WORKFLOW C2 |
| "fast", "many users" | nothing yet; a cache once something has been measured to be slow | WORKFLOW G5 |

Write the plan in `docs/ROADMAP.md` before the first line of code, the domains that
others refer to first:

```
1. order                                                  TODO
   holds: customer_id, total, status (DRAFT, PAID, CANCELED)
   rules: only a draft can be paid; a paid order is canceled by an admin only
   can:   a customer places, pays, cancels and lists their own; an admin lists all
   tells: order.paid
2. stock                                                  TODO
   …

Assumptions
- the document does not say whether a canceled order can be paid again: it cannot
```

- **What the document leaves open** is asked, or, when the user does not want to be
  asked, taken in its simplest sense and written under *Assumptions*. It is never
  decided silently.
- The document itself goes into `docs/PROJECT.md`, if the user agrees, so the next
  session has it too. It stays in its own language; what the project writes itself is in
  English.
- **The first item becomes the first domain (step 5).** The others are built after this
  file is gone, each by its recipe: one at a time, from the inside out, with its tests,
  until `make check` is green and its line says `DONE`; only then the next. After a long
  session the plan knows better than you what is done.

## 3. Names

The module, the names people see, and the app domain. Put your own names in the first
line; `APP` is lowercase letters and digits, since it is also a Go package.

```bash
export MODULE=github.com/acme/payments APP=payments

git grep -lz github.com/Serajian/go-hexa-boilerplate -- ':!START_HERE.md' |
  xargs -0 perl -pi -e 's{github\.com/Serajian/go-hexa-boilerplate}{$ENV{MODULE}}g'

perl -pi -e 's/hexag_bp|\bboiler\b|go-hexa-boilerplate/$ENV{APP}/g; s/\bBOILER\b|\bBoiler\b/\u$ENV{APP}/g;
             s/^APP_NAME=$/APP_NAME=$ENV{APP}/; s/boilerplate_group/$ENV{APP}_group/' \
  Makefile .env.example cmd/api/main.go public/templates/index.html docs/asyncapi.yaml \
  deployment/docker/docker-compose.yml deployment/docker/gen-ports.sh

git ls-files | grep boilerplate | while read -r f; do
  to=${f//boilerplate/$APP}; mkdir -p "$(dirname "$to")" && git mv "$f" "$to"
done
git ls-files -z '*.go' '*.md' ':!START_HERE.md' ':!docs/PROJECT.md' | xargs -0 perl -pi -e '
  s/Boilerplate/\u$ENV{APP}/g; s/\bboilerplate(?=[A-Z_`]|\.[A-Z]|",?$)/$ENV{APP}/g;
  s/^package \Kboilerplate$/$ENV{APP}/; s{domain/\Kboilerplate\b}{$ENV{APP}}g'
```

Then install the tools, and see that everything still holds:

```bash
make at-first                  # golangci-lint, the modules, the git hook
make format && make swag
git add -A && make check
```

**Done when** `make check` is green. If the user lets you commit, make the first commit
now, `chore: start from the boilerplate`: step 5 rewrites the example, and from then on
`git show` is how to look at it.

## 4. Settings and the first run

**Ports.** The local stack uses 1000 to 1011, and the api 2010. They are free when this
prints nothing:

```bash
lsof -nP -iTCP -sTCP:LISTEN | grep -E ':(100[0-9]|101[01]|2010) '
```

When they are not, or Docker runs without root and refuses ports below 1024:

| Port | Where |
|---|---|
| the first of the local stack | `BASE_PORT` in the `Makefile`, 4000 for instance |
| Postgres (`BASE_PORT` + 1), Redis (+ 4), Kafka (+ 7) | `.env.example`: `DATABASE_1_PORT`, `DATABASE_2_PORT`, `MQ_1_PORT`, `MQ_2_PORT` |
| Kafka, as other services read it | `docs/asyncapi.yaml`, under `servers` |
| the api | `APP_PORT` in `.env.example`, and `deployment/docker/prometheus/prometheus.yml` |
| what the documents say of them | `README.md`, and the end of ARCHITECTURE §7 |

**`.env`.** Copy the example and fill in the two secrets that are empty and required (all
the keys are in ARCHITECTURE §6):

```bash
cp .env.example .env
SIG=$(openssl rand -base64 48) PASS=$(openssl rand -hex 8) perl -pi -e '
  s/^JWT_SIGNATURE=$/JWT_SIGNATURE=$ENV{SIG}/; s/^FIRST_ADMIN_PASSWORD=$/FIRST_ADMIN_PASSWORD=$ENV{PASS}/' .env
```

**Run.**

```bash
make docker-up                 # Postgres, Redis, Kafka, Prometheus, …; waits until they are healthy
make run                       # migrates, then runs the api and the worker until it is stopped
```

`make run` does not end by itself: run it in the background or in a terminal of its own.
From another one:

```bash
API=localhost:$(grep '^APP_PORT=' .env | cut -d= -f2)/api
PASS=$(grep '^FIRST_ADMIN_PASSWORD=' .env | cut -d= -f2-)
curl -s $API/readyz
TOKEN=$(curl -s $API/v1/auth/login -d "{\"username\":\"admin\",\"password\":\"$PASS\"}" |
  sed -E 's/.*"token":"([^"]+)".*/\1/')
curl -s $API/v1/admin/game -H "Authorization: Bearer $TOKEN"
```

When the app does not start, its last line says why (the table is in ARCHITECTURE §3.1).
An answer of 429 means more than 2 requests a second.

**Done when** the last line answers with an empty list. Stop the app; the stack may stay
up. In a terminal that is Ctrl-C; in the background, `kill -INT -- -<group>`, where the
group of `make run` is what `ps -o pgid= -p <its pid>` prints. (Killing `make` alone leaves
the api and the worker running. The `Error 1` it prints at the end is `go run`'s, not the
app's.)

## 5. The first domain

Rename the example to the first item of the plan. Every file, table, topic, route and test
that says `game` follows; CONVENTION and WORKFLOW go on explaining with `game`. (When the
first domain is called `game`, there is nothing to rename.)

```bash
export OLD=game NEW=order      # singular, lowercase letters only
git ls-files | grep "$OLD" | while read -r f; do
  to=${f//$OLD/$NEW}; mkdir -p "$(dirname "$to")" && git mv "$f" "$to"
done
git ls-files -z ':!START_HERE.md' ':!docs/PROJECT.md' ':!docs/ROADMAP.md' \
  ':!docs/CONVENTION.md' ':!docs/WORKFLOW.md' | xargs -0 perl -pi -e '
  s/$ENV{OLD}/$ENV{NEW}/g; s/\u$ENV{OLD}/\u$ENV{NEW}/g; s/\U$ENV{OLD}/\U$ENV{NEW}/g'
perl -pi -e 's/GAME/\U$ENV{NEW}/; s/game/$ENV{NEW}/ if /^MQ_TOPIC/' .env      # it is not in git
make format && make swag
git add -A && make check
```

The plural is made by adding an `s`: for `category`, go over `git grep -n -i categorys`
by hand.

It still holds what a game holds. Make it the real thing, the test before the code:

1. **its rules** — `service_test.go` says what must and must not be; then `validate` and
   `apply` in `entity.go`, the values in `types.go`, the errors in `errors.go`;
2. **its fields** — out with a game's and in with its own, along the files of WORKFLOW C3;
3. **its table** — edit `migrations/0001_…` itself, then start over with an empty
   database: `make reset-docker`;
4. **what can be done with it** — the actions of the plan, WORKFLOW C;
5. **what it does not need** (the cache, the event, the endless list, the delete) — out, as
   WORKFLOW B says under *Take out what it does not have*; without any event, B2 too.

**Done when** `make check` and `make test-integration` are green, the app runs, its routes
answer what the plan says, and its line in the plan says `DONE`.

## 6. The documents

| File | Do |
|---|---|
| `README.md` | the title and the paragraphs below it: the project's name, and what it does. In *Run it*, the `curl` with a body that fits the first domain, and without the row `APP_NAME`: `.env.example` has it now |
| `CLAUDE.md` | its first paragraph. A rule that only this project has goes below the ones there |
| `docs/ARCHITECTURE.md` | §1, what the project is for; the domains in §2, the routes in §3.2, the tables and topics in §5, the keys in §6 |
| `docs/CONVENTION.md`, `docs/WORKFLOW.md` | nothing: they hold as they are |
| `docs/asyncapi.yaml` | the messages of the first domain |
| `docs/ROADMAP.md` | the plan, with what is done |

**Done when** `git grep -n -i boiler -- ':!START_HERE.md'` shows only the introductions of
`docs/CONVENTION.md` and `docs/WORKFLOW.md`, the last paragraph of CONVENTION, and the notes
that begin `CLAUDE.md` and `README.md`.

## 7. The end

- [ ] `make check` and `make test-integration` are green.
- [ ] The check of CONVENTION §1 prints nothing.
- [ ] `docs/ROADMAP.md` says what is done, what comes next, and what was assumed.
- [ ] You could explain to somebody else where the next feature goes, without this file.

Then delete this file, and the notes that lead to it:

```bash
git rm -qf START_HERE.md
perl -0pi -e 's/<!-- START_HERE.*?END_START_HERE -->\n\n?//s' CLAUDE.md README.md
git grep -n START_HERE         # prints nothing
make format && git add -A && make check
```

The commit, if the user lets you make it, says what the first domain does
(`feat(order): …`), or `chore: start from the boilerplate` if it is the first one; the hook
runs `make check` once more. Whether to push is the user's to say.

From here on, `CLAUDE.md` and `docs/` are all there is. The plan goes on with its next
item, and before the first deploy there is a checklist in ARCHITECTURE §7.
