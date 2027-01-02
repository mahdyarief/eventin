# Eventin — one entry point for both halves of the repo.
#
# The server keeps its own Makefile for migrations and Go-only targets; this
# root file is the shortcut for the day-to-day loop.

SHELL := /bin/bash
SERVER_DIR := server
WEB_DIR := web
PNPM ?= corepack pnpm
COMPOSE ?= docker compose

## help: print this help message
.PHONY: help
help:
	@echo 'Usage:'
	@sed -n 's/^##//p' $(MAKEFILE_LIST) | column -t -s ':' | sed -e 's/^/ /'

## install: install web dependencies and download Go modules
.PHONY: install
install:
	cd $(WEB_DIR) && $(PNPM) install
	cd $(SERVER_DIR) && go mod download

## dev: run the API and the Vite dev server together
.PHONY: dev
dev:
	@echo 'API on :8080, web on :3000. Ctrl-C stops both.'
	@trap 'kill 0' EXIT; \
		($(MAKE) -C $(SERVER_DIR) run) & \
		(cd $(WEB_DIR) && $(PNPM) dev) & \
		wait

## dev-server: run only the API (needs a reachable PostgreSQL)
.PHONY: dev-server
dev-server:
	$(MAKE) -C $(SERVER_DIR) run

## dev-web: run only the Vite dev server (proxies /api to :8080)
.PHONY: dev-web
dev-web:
	cd $(WEB_DIR) && $(PNPM) dev

## build: build the SPA and embed it into a single API binary
.PHONY: build
build:
	cd $(SERVER_DIR) && $(MAKE) build

## build-web: build the SPA only, into web/dist
.PHONY: build-web
build-web:
	cd $(WEB_DIR) && $(PNPM) build

## test: run the Go and web unit test suites
.PHONY: test
test:
	cd $(SERVER_DIR) && go test ./...
	node --experimental-strip-types --test $(WEB_DIR)/src/lib/*.test.ts

## test-integration: run Go integration tests against PostgreSQL (requires TEST_DB_DSN)
.PHONY: test-integration
test-integration:
	cd $(SERVER_DIR) && REQUIRE_INTEGRATION=1 go test ./cmd/api -v
	cd $(SERVER_DIR) && REQUIRE_INTEGRATION=1 go test ./internal/mcpserver -run TestStorefrontToolsAgainstRealREST -v
	cd $(SERVER_DIR) && REQUIRE_INTEGRATION=1 go test ./internal/repositories -v

## lint: vet the Go code, lint and typecheck the web app
.PHONY: lint
lint:
	cd $(SERVER_DIR) && go vet ./...
	# linux/arm64 lacks some syscalls of amd64 (e.g. dup2), so check that tests compile there too.
	cd $(SERVER_DIR) && GOOS=linux GOARCH=arm64 go vet ./cmd/api
	cd $(WEB_DIR) && $(PNPM) lint
	cd $(WEB_DIR) && $(PNPM) exec tsc --noEmit

## fmt: format the web app with Prettier and the Go code with gofmt
.PHONY: fmt
fmt:
	cd $(WEB_DIR) && $(PNPM) format
	cd $(SERVER_DIR) && "$$(go env GOROOT)/bin/gofmt" -w .

## audit: run the gofi and vine layer/env audits (needs the ai-coding-skills plugin)
.PHONY: audit
audit:
	./scripts/skill-audit.sh

## hooks: enable versioned Git hooks in this clone
.PHONY: hooks
hooks:
	@test -z "$$(git config --get core.hooksPath)" || test "$$(git config --get core.hooksPath)" = .githooks || { echo 'Existing hooksPath detected. Integrate .githooks manually.'; exit 1; }
	git config --local core.hooksPath .githooks

## test-hooks: exercise Git checks with an isolated index
.PHONY: test-hooks
test-hooks:
	bash scripts/test-hooks.sh

## check-size: check all source files, including untracked code
.PHONY: check-size
check-size:
	node scripts/check-code.mjs

## check: everything CI would run — format check, lint, tests, skill audits
.PHONY: check
check: check-size
	cd $(WEB_DIR) && $(PNPM) format:check
	cd $(SERVER_DIR) && "$$(go env GOROOT)/bin/gofmt" -l . | tee /tmp/eventin-gofmt.out && test ! -s /tmp/eventin-gofmt.out
	$(MAKE) lint
	$(MAKE) test
	$(MAKE) audit

## db-up: start PostgreSQL in the background
.PHONY: db-up
db-up:
	$(COMPOSE) up -d postgres

## db-down: stop PostgreSQL (the volume is kept)
.PHONY: db-down
db-down:
	$(COMPOSE) down

## db-reset: delete the database volume and start a clean PostgreSQL
.PHONY: db-reset
db-reset:
	$(COMPOSE) down -v
	$(COMPOSE) up -d postgres

## clean: remove build output
.PHONY: clean
clean:
	rm -rf $(WEB_DIR)/dist $(SERVER_DIR)/bin
	rm -rf $(SERVER_DIR)/internal/web/dist
	mkdir -p $(SERVER_DIR)/internal/web/dist
	touch $(SERVER_DIR)/internal/web/dist/.gitkeep
