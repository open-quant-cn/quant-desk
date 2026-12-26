BINARY_NAME=quant-desk
BUILD_DIR=./bin
CLEANUP ?=
TEST_CLEANUP := $(if $(CLEANUP),--cleanup,)

.PHONY: build fmt lint vet check test test-cover test-clean

build: ## Build the binary
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(BINARY_NAME) .

fmt: ## Format Go code
	go fmt ./...

lint: ## Run golangci-lint
	@command -v golangci-lint >/dev/null 2>&1 || { echo "golangci-lint is required; install it with 'go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest'"; exit 1; }
	golangci-lint run ./...

vet: ## Run go vet
	go vet ./...

check: fmt vet lint test ## Run all checks

test: ## Run tests
	sh scripts/test.sh --verbose $(TEST_CLEANUP)

test-cover: ## Run tests with coverage
	sh scripts/test.sh --cover $(TEST_CLEANUP)

test-clean: ## Stop test services and remove their volumes
	docker compose -f docker-compose-test.yml -p quant-desk-test down -v
