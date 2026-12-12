# Go 固有の操作。make -C backend <target> でルートからも実行できる。
.DEFAULT_GOAL := help

GO ?= go
GOLANGCI_LINT ?= golangci-lint
GOLANGCI_LINT_VERSION := 2.15.0

.PHONY: help check generate check-generated lint lint-config lint-format format test build run

help:
	@echo "check        Validate generated code, config, lint, formatting and tests"
	@echo "generate     Regenerate code from api/openapi.yaml and SQL queries"
	@echo "lint         All linters and read-only formatting check"
	@echo "format       Format all Go sources"
	@echo "test         Run Go tests"
	@echo "build        Build bin/PeppeSteak"
	@echo "run          Run the composition-root skeleton"

# CI（.github/workflows/ci.yml）は依存を target ごとに分けて並列に走らせる。依存を変えたら CI も揃える。
check: check-generated lint test

# api/openapi.yaml と SQL query から生成するコード。手で編集しない。
generate:
	cp ../api/openapi.yaml internal/presentation/openapidefinition/openapi.yaml
	$(GO) tool oapi-codegen -config oapi-codegen.yaml ../api/openapi.yaml
	./scripts/generate-unimplemented.sh
	$(GO) run ./cmd/generate-sqlc-schema
	$(GO) tool sqlc generate -f sqlc.yaml
	$(GO) generate ./internal/infrastructure/...

# 生成し直しても差分が出ないこと（契約を変えて generate を忘れていない）を確かめる。
check-generated:
	@set -eu; \
	before=$$(mktemp -d); \
	trap 'rm -rf "$$before"' EXIT; \
	cp -R internal/presentation/openapi "$$before/openapi"; \
	cp -R internal/presentation/openapidefinition "$$before/openapidefinition"; \
	cp -R internal/infrastructure/identity/ent "$$before/ent"; \
	cp -R internal/infrastructure/identity/sqlc "$$before/identity-sqlc"; \
	cp -R internal/infrastructure/lending/sqlc "$$before/lending-sqlc"; \
	cp -R internal/infrastructure/compute/sqlc "$$before/compute-sqlc"; \
	$(MAKE) generate; \
	if ! diff -qr "$$before/openapi" internal/presentation/openapi || \
		! diff -qr "$$before/openapidefinition" internal/presentation/openapidefinition || \
		! diff -qr "$$before/ent" internal/infrastructure/identity/ent || \
		! diff -qr "$$before/identity-sqlc" internal/infrastructure/identity/sqlc || \
		! diff -qr "$$before/lending-sqlc" internal/infrastructure/lending/sqlc || \
		! diff -qr "$$before/compute-sqlc" internal/infrastructure/compute/sqlc; then \
		echo "generated code changed: run 'make -C backend generate' and review the diff"; \
		exit 1; \
	fi

lint: lint-config lint-format
	$(GOLANGCI_LINT) run --config golangci.yml ./...

lint-config:
	$(GOLANGCI_LINT) version
	$(GOLANGCI_LINT) config verify --config golangci.yml

lint-format:
	$(GOLANGCI_LINT) fmt --config golangci.yml --diff

format:
	$(GOLANGCI_LINT) fmt --config golangci.yml

test:
	$(GO) test ./...

build:
	$(GO) build -o bin/PeppeSteak ./cmd/PeppeSteak

run:
	$(GO) run ./cmd/PeppeSteak
