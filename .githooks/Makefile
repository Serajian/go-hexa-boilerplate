.PHONY: lint lint-fix format check-comments check-comments-v2

COLOR_RESET=\033[0m
COLOR_GREEN=\033[32m
COLOR_YELLOW=\033[33m
COLOR_RED=\033[31m

lint-fix:
	@echo "$(COLOR_YELLOW)🔧 Running golangci-lint with --fix...$(COLOR_RESET)"
	@golangci-lint run --fix --timeout 2m || true

lint:
	@echo "$(COLOR_YELLOW)🧪 Verifying after autofix...$(COLOR_RESET)"
	@golangci-lint run --timeout 2m || (echo "$(COLOR_RED)❌ golangci-lint found issues after autofix.$(COLOR_RESET)" && exit 1)

format:
	@echo "$(COLOR_YELLOW)🎨 Formatting code with goimports and gofmt...$(COLOR_RESET)"
	@goimports -w .
	@gofmt -s -w .
	@gofumpt -extra -w .
	@echo "$(COLOR_GREEN)✅ Code formatted successfully.$(COLOR_RESET)"

