BACKEND := backend
FRONTEND := frontend

.PHONY: help web web-setup web-check run simulate aicheck phone-key passphrase migrate build test lint fmt check

help: ## List the available commands
	@grep -E '^[a-z-]+:.*##' $(MAKEFILE_LIST) | awk -F ':.*## ' '{printf "  %-10s %s\n", $$1, $$2}'

run: ## Start the API server, using .env if it exists
	@set -a; [ ! -f .env ] || . ./.env; set +a; cd $(BACKEND) && go run ./cmd/server

web-setup: ## Install the website's packages
	cd $(FRONTEND) && npm ci

web: ## Start the website on port 3000
	@[ -f $(FRONTEND)/node_modules/.package-lock.json ] || { echo 'The packages are missing. Run "make web-setup" first and wait until it is done.'; exit 1; }
	cd $(FRONTEND) && npm run dev

web-check: ## Check, test and build the website
	cd $(FRONTEND) && npm run check

simulate: ## Play a practice search with simulated calls (about a minute and a half)
	cd $(BACKEND) && go run ./cmd/simulate

aicheck: ## Measure how well the AI model understands callers (MODEL=name PAUSE=12s)
	@set -a; [ ! -f .env ] || . ./.env; set +a; cd $(BACKEND) && go run ./cmd/aicheck $(if $(MODEL),-model $(MODEL)) $(if $(PAUSE),-pause $(PAUSE))

phone-key: ## Make a new PHONE_KEY for .env
	@cd $(BACKEND) && go run ./cmd/secrets phone-key

passphrase: ## Turn a family's passphrase into a hash for the community file
	@printf 'Passphrase (it stays hidden): '; stty -echo; read -r phrase; stty echo; printf '\n'; cd $(BACKEND) && printf '%s\n' "$$phrase" | go run ./cmd/secrets passphrase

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

check: lint test build web-check ## Everything CI runs
