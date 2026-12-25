BACKEND := backend

.PHONY: help run simulate aicheck migrate build test lint fmt check

help: ## List the available commands
	@grep -E '^[a-z]+:.*##' $(MAKEFILE_LIST) | awk -F ':.*## ' '{printf "  %-10s %s\n", $$1, $$2}'

run: ## Start the API server, using .env if it exists
	@set -a; [ ! -f .env ] || . ./.env; set +a; cd $(BACKEND) && go run ./cmd/server

simulate: ## Play a practice search with simulated calls (about a minute)
	cd $(BACKEND) && go run ./cmd/simulate

aicheck: ## Measure how well the AI model in .env understands callers
	@set -a; [ ! -f .env ] || . ./.env; set +a; cd $(BACKEND) && go run ./cmd/aicheck

migrate: ## Bring the database in .env up to date
	@set -a; [ ! -f .env ] || . ./.env; set +a; cd $(BACKEND) && go run ./cmd/migrate

build: ## Build all binaries into backend/bin
	cd $(BACKEND) && go build -o bin/ ./cmd/...

test: ## Run every test with the race detector
	cd $(BACKEND) && go test -race -count=1 ./...

lint: ## Run static checks
	cd $(BACKEND) && golangci-lint run ./...

fmt: ## Format the code
	cd $(BACKEND) && gofmt -w .

check: lint test build ## Everything CI runs
