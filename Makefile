# ==================================================================================== #
# VARIABLES
# ==================================================================================== #

APP_NAME := hexag_bp
BASE_PORT ?= 1000
BUILD_DIR := build
MAIN := ./cmd/server

DOCKER_DIR := deployment/docker
DOCKER_COMPOSE := $(DOCKER_DIR)/docker-compose.yml
DOCKER_ENV_FILE := $(DOCKER_DIR)/.env
VOLUMES_DIR := $(DOCKER_DIR)/volumes

MIGRATIONS_DIR := migrations

COLOR_RESET=\033[0m
COLOR_GREEN=\033[32m
COLOR_YELLOW=\033[33m
COLOR_RED=\033[31m
COLOR_BLUE=\033[34m

TEST_TIMEOUT=10m
INTEGRATION_TEST_TIMEOUT=15m

# The one dev tool: golangci-lint lints, and formats (gofumpt, gci, golines).
# Pinned so every machine and the hook agree; bump it here only. Taken from
# PATH (e.g. Homebrew), else from where `make setup-dev` installs it.
GOLANGCI_LINT_VERSION := v2.14.0
GOLANGCI_LINT ?= $(shell command -v golangci-lint 2>/dev/null || echo $$(go env GOPATH)/bin/golangci-lint)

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
build: ## [Build] Build the app binary into ./build
	@echo "$(COLOR_YELLOW)🔨 Building app...$(COLOR_RESET)"
	@mkdir -p $(BUILD_DIR)
	@go build -o $(BUILD_DIR)/$(APP_NAME) $(MAIN)
	@echo "$(COLOR_GREEN)✅ Build complete.$(COLOR_RESET)"

# ==================================================================================== #
# RUN
# ==================================================================================== #
.PHONY: run
run: ## [Run] Run the app locally
	@echo "$(COLOR_YELLOW)🚀 Running app...$(COLOR_RESET)"
	@APP_ENV=$${APP_ENV:-local} go run $(MAIN)

.PHONY: brun
brun: build ## [Run] Build and run the binary
	@echo "$(COLOR_YELLOW)🚀 Running built app...$(COLOR_RESET)"
	@./$(BUILD_DIR)/$(APP_NAME)

# ==================================================================================== #
# DOC
# ==================================================================================== #
.PHONY: swag
swag: ## [Doc] Generate doc for api by swagger
	@echo "$(COLOR_YELLOW)✍️ Generating api doc...$(COLOR_RESET)"
	@swag init -g cmd/server/main.go -o docs --parseInternal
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

.PHONY: clean-branches
clean-branches: ## [Git] Delete all local branches except master,main and dev
	@echo "$(COLOR_YELLOW)🗑️ Cleaning local branches (except main,master & dev)...$(COLOR_RESET)"
	@git branch | grep -vE "main|master|dev" | xargs git branch -D
	@git fetch --prune
	@echo "$(COLOR_GREEN)✅ Local branches cleaned.$(COLOR_RESET)"

.PHONY: dev
dev: ## [Git] Go to dev, sync it with the remote, drop local branches already merged there
	@if [ -n "$$(git status --porcelain --untracked-files=no)" ]; then \
		echo "$(COLOR_RED)✋ You have uncommitted changes.$(COLOR_RESET)"; \
		git status --short --untracked-files=no; \
		echo "$(COLOR_RED)   Checking out dev would carry them onto dev, which is exactly what we never do.$(COLOR_RESET)"; \
		echo "$(COLOR_RED)   Commit them on your branch, or stash them, then run make dev again.$(COLOR_RESET)"; \
		exit 1; \
	fi
	@echo "$(COLOR_YELLOW)🔀 Switching to dev...$(COLOR_RESET)"
	@git checkout dev
	@echo "$(COLOR_YELLOW)📡 Fetching every remote (pruning branches deleted upstream)...$(COLOR_RESET)"
	@git fetch --all --prune
	@echo "$(COLOR_YELLOW)⬇️  Pulling dev...$(COLOR_RESET)"
	@git pull --ff-only
	@echo "$(COLOR_YELLOW)🗑️  Deleting local branches already merged into origin/dev...$(COLOR_RESET)"
	@merged=$$(git branch --merged origin/dev --format='%(refname:short)' \
		| grep -vE '^(dev|main|master)$$' || true); \
	if [ -z "$$merged" ]; then \
		echo "   nothing to delete"; \
	else \
		echo "$$merged" | xargs -n1 git branch -d; \
	fi
	@stale=$$(git branch -vv | grep ': gone\]' | sed -E 's/^\*? *([^ ]+).*/\1/' \
		| grep -vE '^(dev|main|master)$$' || true); \
	if [ -n "$$stale" ]; then \
		echo "$(COLOR_YELLOW)⚠️  Gone upstream but NOT merged into origin/dev — squashed, or genuinely unmerged work.$(COLOR_RESET)"; \
		echo "$(COLOR_YELLOW)   Left alone on purpose. Check, then delete by hand:$(COLOR_RESET)"; \
		echo "$$stale" | sed 's/^/   git branch -D /'; \
	fi
	@echo "$(COLOR_GREEN)✅ dev is up to date.$(COLOR_RESET)"

# ==================================================================================== #
# DOCKER
# ==================================================================================== #
.PHONY: docker-build
docker-build: ## [Docker] Build Docker image
	@echo "$(COLOR_YELLOW)🐳 Building Docker image...$(COLOR_RESET)"
	@docker build -t $(APP_NAME):latest -f $(DOCKER_DIR)/Dockerfile .
	@echo "$(COLOR_GREEN)✅ Docker image built.$(COLOR_RESET)"

.PHONY: gen-ports
gen-ports: ## [Docker] Generate docker env file (ports + app name)
	@chmod +x scripts/gen-ports-env.sh
	@APP_NAME=$(APP_NAME) ./scripts/gen-ports-env.sh $(BASE_PORT) $(DOCKER_ENV_FILE)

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

.PHONY: docker-hard-down
docker-hard-down: docker-down del-volumes ## [Docker] Stop docker-compose + del-volumes
	@echo "$(COLOR_GREEN)🐳 Docker Hard Down Completed.$(COLOR_RESET)"

.PHONY: reset-docker
reset-docker: del-volumes docker-up ## [Docker] Reset docker environment (down -> delete -> up)
	@echo "$(COLOR_GREEN)🐳♻️ Docker environment reset complete.$(COLOR_RESET)"

# ==================================================================================== #
# MIGRATIONS
# ==================================================================================== #

.PHONY: migrate-up
migrate-up: ## [Migrations] Apply database migrations
	@echo "$(COLOR_YELLOW)📂 Running migrations up...$(COLOR_RESET)"
	@migrate -path $(MIGRATIONS_DIR) -database "postgres://admin:admin@localhost:5432/boiler_db?sslmode=disable" up
	@echo "$(COLOR_GREEN)✅ Migrations applied.$(COLOR_RESET)"

.PHONY: migrate-down
migrate-down: ## [Migrations] Roll back database migrations
	@echo "$(COLOR_YELLOW)📂 Running migrations down...$(COLOR_RESET)"
	@migrate -path $(MIGRATIONS_DIR) -database "postgres://admin:admin@localhost:5432/boiler_db?sslmode=disable" down
	@echo "$(COLOR_GREEN)✅ Migrations rolled back.$(COLOR_RESET)"

# ==================================================================================== #
# TEST & BENCH
# ==================================================================================== #

.PHONY: test
test: test-unit test-integration ## [Test] Run unit + integration tests

.PHONY: test-unit
test-unit: ## [Test] Run unit tests
	@echo "$(COLOR_BLUE)→ Running unit tests...$(COLOR_RESET)"
	@go test -v -race -timeout=$(TEST_TIMEOUT) ./...
	@echo "$(COLOR_GREEN)✓ Unit tests passed$(COLOR_RESET)"

.PHONY: test-integration
test-integration: ## [Test] Run integration tests
	@echo "$(COLOR_BLUE)→ Running integration tests...$(COLOR_RESET)"
	@go test -v -timeout=$(INTEGRATION_TEST_TIMEOUT) ./tests/integration/...
	@echo "$(COLOR_GREEN)✓ Integration tests passed$(COLOR_RESET)"

.PHONY: test-short
test-short: ## [Test] Run only short tests
	@echo "$(COLOR_BLUE)→ Running short tests...$(COLOR_RESET)"
	@go test -v -short -race ./...

.PHONY: test-verbose
test-verbose: ## [Test] Run tests with verbose output (no cache)
	@go test -v -race -timeout=$(TEST_TIMEOUT) ./... -count=1

.PHONY: test-coverage
test-coverage: ## [Test] Generate coverage report
	@echo "$(COLOR_BLUE)→ Running tests with coverage...$(COLOR_RESET)"
	@go test ./... -coverprofile=coverage.out -coverpkg=./internal/...
	@go tool cover -func=coverage.out | grep total | awk '{print "$(COLOR_GREEN)✓ Total coverage: " $$3 "$(COLOR_RESET)"}'

.PHONY: bench
bench: ## [Test] Run benchmarks
	@echo "$(COLOR_BLUE)→ Running benchmarks...$(COLOR_RESET)"
	@go test -bench=. -benchmem ./...