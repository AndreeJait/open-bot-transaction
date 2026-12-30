SQLC_VERSION     := v1.31.1
GOLANGCI_VERSION := v2.16

.DEFAULT_GOAL := help
.PHONY: help generate lint test run
help: ## Show this help
	@awk 'BEGIN {FS = ":.*## "} /^[a-z-]+:.*## / {printf "  %-10s %s\n", $$1, $$2}' $(MAKEFILE_LIST)
generate: ## Generate the sqlc code after changing db/
	go run github.com/sqlc-dev/sqlc/cmd/sqlc@$(SQLC_VERSION) generate
lint: ## Lint
	go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_VERSION) run ./...
test: ## All tests. The scenarios need TEST_POSTGRES_URL, an empty database they may wipe
	go vet ./... && go test -race -count=1 ./...
run: ## Run the API; set the variables of .env.example first
	go run ./cmd/api
