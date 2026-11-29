# Common tasks. Run `make help` to list them.
# Everything that needs Node runs inside Docker, so only Go and Docker are required.

COMPOSE := docker compose -f deploy/docker-compose.yml
NODE    := docker run --rm -v "$(CURDIR)/web:/web" -w /web node:22-alpine

.DEFAULT_GOAL := help

.PHONY: help
help: ## Show this help
	@grep -hE '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*## "}; {printf "  \033[36m%-12s\033[0m %s\n", $$1, $$2}'

## ---- Running the stack ----

.PHONY: up
up: ## Start everything and open http://localhost:8080
	./scripts/bootstrap.sh

.PHONY: down
down: ## Stop everything and delete all SPIRE state
	$(COMPOSE) --profile intruder down -v --remove-orphans
	rm -f deploy/.env deploy/spire/bootstrap.crt

.PHONY: logs
logs: ## Follow logs from all services
	$(COMPOSE) logs -f

.PHONY: intruder
intruder: ## Start the intruder workload (rejected by the demo server)
	$(COMPOSE) --profile intruder up -d --build demo-intruder

## ---- Development ----

.PHONY: test
test: test-go test-web ## Run all tests

.PHONY: test-go
test-go: ## Run Go tests
	go test -race ./...

.PHONY: test-web
test-web: web-deps ## Run frontend tests
	$(NODE) npm test

.PHONY: lint
lint: ## Check formatting and run go vet + TypeScript checks
	@test -z "$$(gofmt -l cmd internal demo web)" || (echo "Run 'gofmt -w' on:"; gofmt -l cmd internal demo web; exit 1)
	go vet ./...
	$(NODE) npm run typecheck

.PHONY: web
web: web-deps ## Build the frontend into web/dist
	$(NODE) npm run build
	@touch web/dist/.gitkeep

.PHONY: web-deps
web-deps:
	@test -d web/node_modules || $(NODE) npm ci --no-audit --no-fund

.PHONY: build
build: web ## Build the control-room binary into bin/
	go build -o bin/control-room ./cmd/control-room
