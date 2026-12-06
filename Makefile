# ==================================================================================== #
# VARIABLES
# ==================================================================================== #

APP_NAME := hexag_bp
BASE_PORT ?= 1000
BUILD_DIR := build
# What a program's name is put after to run it; brun puts it after $(BUILD_DIR)/.
RUN := go run ./cmd/

DOCKER_DIR := deployment/docker
DOCKER_COMPOSE := $(DOCKER_DIR)/docker-compose.yml
DOCKER_ENV_FILE := $(DOCKER_DIR)/.env
VOLUMES_DIR := $(DOCKER_DIR)/volumes

COLOR_RESET=\033[0m
COLOR_GREEN=\033[32m
COLOR_YELLOW=\033[33m
COLOR_RED=\033[31m
COLOR_BLUE=\033[34m

TEST_TIMEOUT=10m

# The one installed dev tool: golangci-lint lints, and formats (gofumpt, gci,
# golines). Pinned so every machine and the hook agree; bump it here only. Taken
# from PATH (e.g. Homebrew), else from where `make setup-dev` installs it.
GOLANGCI_LINT_VERSION := v2.15.0
GOLANGCI_LINT ?= $(shell command -v golangci-lint 2>/dev/null || echo $$(go env GOPATH)/bin/golangci-lint)

# swag runs through go run at the version go.mod pins: nothing to install.
SWAG := go run github.com/swaggo/swag/cmd/swag@$(shell go list -m -f '{{.Version}}' github.com/swaggo/swag)

# govulncheck runs through go run too, at the version pinned here.
GOVULNCHECK := go run golang.org/x/vuln/cmd/govulncheck@v1.10.0

# Default target
.DEFAULT_GOAL := help

# ==================================================================================== #
# HELP
# ==================================================================================== #

.PHONY: help
help: ## [Help] Show this help
	@echo ""
	@echo "Usage:"
	@echo "  make <target>"
	@echo ""
	@awk 'BEGIN { FS=":.*## "; } \
	/^[a-zA-Z0-9][a-zA-Z0-9_-]*:.*## / { \
		target=$$1; desc=$$2; \
		group="Other"; \
		if (substr(desc,1,1)=="[") { \
			rb=index(desc,"]"); \
			if (rb>0) { \
				group=substr(desc,2,rb-2); \
				desc=substr(desc,rb+1); \
				gsub(/^[ \t]+/,"",desc); \
			} \
		} \
		items[group]=items[group] sprintf("  \033[36m%-18s\033[0m %s\n", target, desc); \
		if (!(group in seen)) { order[++n]=group; seen[group]=1 } \
	} \
	END { \
		for (i=1; i<=n; i++) { \
			g=order[i]; \
			printf "\033[33m%s\033[0m\n", g; \
			printf "%s\n", items[g]; \
		} \
	}' $(MAKEFILE_LIST)
	@echo ""

# ==================================================================================== #
# SETUP & DEPENDENCIES
# ==================================================================================== #
.PHONY: at-first
at-first: setup-dev deps git-precommit ## [Setup] First-time setup (tools + deps + git hook)

.PHONY: setup-dev
setup-dev: ## [Setup] Install the pinned golangci-lint (linter and formatter)
	@echo "$(COLOR_YELLOW)📦 Installing golangci-lint $(GOLANGCI_LINT_VERSION)...$(COLOR_RESET)"
	@go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)
	@echo "$(COLOR_GREEN)✅ Dev tools installed successfully.$(COLOR_RESET)"

.PHONY: deps
deps: ## [Setup] Tidy and download Go modules
	@echo " 📦 Downloading and cleaning dependencies..."
	@go mod tidy
	@go mod download
	@echo " ✅ Dependencies are up to date."

# ==================================================================================== #
# BUILD
# ==================================================================================== #
.PHONY: build
build: ## [Build] Build the programs (migrate, api, worker) into ./build
	@echo "$(COLOR_YELLOW)🔨 Building app...$(COLOR_RESET)"
	@go build -o $(BUILD_DIR)/ ./cmd/...
	@echo "$(COLOR_GREEN)✅ Build complete.$(COLOR_RESET)"

# ==================================================================================== #
# RUN
# ==================================================================================== #
.PHONY: run
run: migrate ## [Run] Run the whole app locally: migrate, then the api and the worker
	@$(MAKE) --no-print-directory -j2 run-api run-worker

.PHONY: migrate
migrate: ## [Run] Bring the database tables up to date
	@echo "$(COLOR_YELLOW)🚀 Migrating the database...$(COLOR_RESET)"
	@APP_ENV=$${APP_ENV:-local} $(RUN)migrate

.PHONY: run-api
run-api: ## [Run] Run the api only (HTTP)
	@echo "$(COLOR_YELLOW)🚀 Running the api...$(COLOR_RESET)"
	@APP_ENV=$${APP_ENV:-local} $(RUN)api

.PHONY: run-worker
run-worker: ## [Run] Run the worker only (Kafka messages and scheduled jobs)
	@echo "$(COLOR_YELLOW)🚀 Running the worker...$(COLOR_RESET)"
	@APP_ENV=$${APP_ENV:-local} $(RUN)worker

.PHONY: brun
brun: build ## [Run] Build the programs, then run the whole app
	@$(MAKE) --no-print-directory run RUN=./$(BUILD_DIR)/

# ==================================================================================== #
# DOC
# ==================================================================================== #
.PHONY: swag
swag: ## [Doc] Generate the Swagger doc from the handler annotations
	@echo "$(COLOR_YELLOW)✍️ Generating api doc...$(COLOR_RESET)"
	@$(SWAG) init -d cmd/api,internal/adapters/driving/http -g main.go -o docs --parseInternal
	@echo "$(COLOR_GREEN)📚 Generated.$(COLOR_RESET)"

# ==================================================================================== #
# FORMAT, LINT, CHECK
# ==================================================================================== #
.PHONY: format
format: ## [Format] Format the code in place (gofumpt, gci, golines) and tidy go.mod
	@echo "$(COLOR_YELLOW)🧹 Formatting...$(COLOR_RESET)"
	@$(GOLANGCI_LINT) fmt ./...
	@go mod tidy
	@echo "$(COLOR_GREEN)✅ Formatted.$(COLOR_RESET)"

.PHONY: lint
lint: ## [Lint] Run golangci-lint, test files included
	@echo "$(COLOR_YELLOW)🧹 Running golangci-lint...$(COLOR_RESET)"
	@$(GOLANGCI_LINT) config verify
	@$(GOLANGCI_LINT) run ./...
	@echo "$(COLOR_GREEN)✅ Lint passed.$(COLOR_RESET)"

.PHONY: lint-fix
lint-fix: format ## [Lint] Format, then golangci-lint --fix
	@echo "$(COLOR_YELLOW)🔧 Running golangci-lint with --fix...$(COLOR_RESET)"
	@$(GOLANGCI_LINT) run --fix ./...
	@echo "$(COLOR_GREEN)✅ Lint autofix done.$(COLOR_RESET)"

.PHONY: check
check: ## [Lint] Everything a commit must pass; reads the code, never writes it
	@echo "$(COLOR_YELLOW)🔎 Format...$(COLOR_RESET)"
	@diff="$$($(GOLANGCI_LINT) fmt --diff ./... 2>&1)"; if [ -n "$$diff" ]; then \
		echo "$$diff"; \
		echo "$(COLOR_RED)✋ Not formatted: run make format, then stage the result.$(COLOR_RESET)"; \
		exit 1; \
	fi
	@echo "$(COLOR_YELLOW)🔎 go.mod...$(COLOR_RESET)"
	@go mod tidy -diff || { echo "$(COLOR_RED)✋ go.mod/go.sum not tidy: run make format.$(COLOR_RESET)"; exit 1; }
	@echo "$(COLOR_YELLOW)🔎 Build...$(COLOR_RESET)"
	@go build ./...
	@$(MAKE) --no-print-directory lint
	@echo "$(COLOR_YELLOW)🔎 Tests...$(COLOR_RESET)"
	@go test -race -timeout=$(TEST_TIMEOUT) ./...
	@echo "$(COLOR_GREEN)✅ All checks passed.$(COLOR_RESET)"

# The vulnerability database is downloaded as a Go module, through GOPROXY:
# vuln.go.dev, where govulncheck looks on its own, refuses some networks.
.PHONY: vuln
vuln: ## [Lint] Look for known vulnerabilities in Go and the modules (needs the network)
	@echo "$(COLOR_YELLOW)🔎 Known vulnerabilities...$(COLOR_RESET)"
	@go mod download golang.org/x/vulndb@master
	@$(GOVULNCHECK) -db "file://$$(go list -m -f '{{.Dir}}' golang.org/x/vulndb@master)/data/osv" ./...

.PHONY: precommit
precommit: format check ## [Lint] Format in place, then run every check

# ==================================================================================== #
# GIT
# ==================================================================================== #
.PHONY: git-precommit
git-precommit: ## [Git] Configure git hooks path and enable pre-commit hook
	@echo "$(COLOR_YELLOW)🔗 Setting up git hooks...$(COLOR_RESET)"
	@git config --local core.hooksPath .githooks
	@chmod +x .githooks/pre-commit
	@echo "$(COLOR_GREEN)✅ Git hooks configured.$(COLOR_RESET)"

# ==================================================================================== #
# DOCKER
# ==================================================================================== #
.PHONY: docker-build
docker-build: ## [Docker] Build Docker image
	@echo "$(COLOR_YELLOW)🐳 Building Docker image...$(COLOR_RESET)"
	@docker build -t $(APP_NAME):local -f $(DOCKER_DIR)/Dockerfile .
	@echo "$(COLOR_GREEN)✅ Docker image built.$(COLOR_RESET)"

.PHONY: gen-ports
gen-ports: ## [Docker] Generate docker env file (ports + app name)
	@APP_NAME=$(APP_NAME) $(DOCKER_DIR)/gen-ports.sh $(BASE_PORT) $(DOCKER_ENV_FILE)

.PHONY: docker-up
docker-up: gen-ports ## [Docker] Start docker-compose
	@echo "$(COLOR_YELLOW)🐳📦 Starting docker-compose...$(COLOR_RESET)"
	@docker compose --env-file $(DOCKER_ENV_FILE) -f $(DOCKER_COMPOSE) up -d --wait
	@echo "$(COLOR_GREEN)✅ Docker services up.$(COLOR_RESET)"

.PHONY: docker-up-app
docker-up-app: gen-ports ## [Docker] Start docker-compose with the app built and run in a container
	@echo "$(COLOR_YELLOW)🐳📦 Starting docker-compose with the app...$(COLOR_RESET)"
	@docker compose --env-file $(DOCKER_ENV_FILE) -f $(DOCKER_COMPOSE) --profile app up -d --build --wait
	@echo "$(COLOR_GREEN)✅ Docker services and app up.$(COLOR_RESET)"

.PHONY: docker-down
docker-down: gen-ports ## [Docker] Stop docker-compose
	@echo "$(COLOR_YELLOW)🐳🛑 Stopping docker-compose...$(COLOR_RESET)"
	@docker compose --env-file $(DOCKER_ENV_FILE) -f $(DOCKER_COMPOSE) --profile app down
	@echo "$(COLOR_GREEN)✅ Docker services down.$(COLOR_RESET)"

.PHONY: del-volumes
del-volumes: docker-down ## [Docker] Remove docker volumes
	@echo "$(COLOR_YELLOW)🐳🗑️ Removing volumes...$(COLOR_RESET)"
	@rm -rf $(VOLUMES_DIR)
	@echo "$(COLOR_GREEN)✅ Volumes removed.$(COLOR_RESET)"

.PHONY: reset-docker
reset-docker: del-volumes docker-up ## [Docker] Reset docker environment (down -> delete -> up)
	@echo "$(COLOR_GREEN)🐳♻️ Docker environment reset complete.$(COLOR_RESET)"

# ==================================================================================== #
# TEST
# ==================================================================================== #

.PHONY: test-unit
test-unit: ## [Test] Run unit tests
	@echo "$(COLOR_BLUE)→ Running unit tests...$(COLOR_RESET)"
	@go test -v -race -timeout=$(TEST_TIMEOUT) ./...
	@echo "$(COLOR_GREEN)✓ Unit tests passed$(COLOR_RESET)"

# The image is the one docker-compose.yml runs. Its data stays in memory, and the
# container goes when the tests end, however they end.
.PHONY: test-integration
test-integration: ## [Test] Run integration tests on a throwaway Postgres (needs Docker)
	@echo "$(COLOR_BLUE)→ Running integration tests...$(COLOR_RESET)"
	@id=$$(docker run -d --rm --tmpfs /var/lib/postgresql/data -p 127.0.0.1::5432 \
		-e POSTGRES_USER=test -e POSTGRES_PASSWORD=test postgres:17-alpine) || exit 1; \
	trap "docker rm -f $$id >/dev/null" EXIT; trap 'exit 1' INT TERM; \
	tries=0; \
	until docker exec $$id pg_isready -q -h 127.0.0.1; do \
		tries=$$((tries + 1)); \
		[ $$tries -lt 60 ] || { echo "Postgres did not start"; docker logs $$id; exit 1; }; \
		sleep 0.5; \
	done; \
	port=$$(docker port $$id 5432/tcp); \
	go test -v -race -count=1 -timeout=$(TEST_TIMEOUT) -tags=integration ./tests/integration \
		-args -postgres-port=$${port##*:}
	@echo "$(COLOR_GREEN)✓ Integration tests passed$(COLOR_RESET)"

.PHONY: test-coverage
test-coverage: ## [Test] Generate coverage report
	@echo "$(COLOR_BLUE)→ Running tests with coverage...$(COLOR_RESET)"
	@go test ./... -coverprofile=coverage.out -coverpkg=./internal/...
	@go tool cover -func=coverage.out | grep total | awk '{print "$(COLOR_GREEN)✓ Total coverage: " $$3 "$(COLOR_RESET)"}'
