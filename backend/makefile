# Go 固有の操作。make -C backend <target> でルートからも実行できる。
.DEFAULT_GOAL := help

GO ?= go
GOLANGCI_LINT ?= golangci-lint
GOLANGCI_LINT_VERSION := 2.14.0

.PHONY: help check generate check-generated lint lint-config lint-format format test build run

help:
	@echo "check        Validate generated code, config, lint, formatting and tests"
	@echo "generate     Regenerate code from api/openapi.yaml and the Ent schema"
	@echo "lint         All linters and read-only formatting check"
	@echo "format       Format all Go sources"
	@echo "test         Run Go tests"
	@echo "build        Build bin/PeppeSteak"
	@echo "run          Run the composition-root skeleton"

check: check-generated lint test

# api/openapi.yaml と Ent の schema から生成するコード。手で編集しない。
generate:
	$(GO) tool oapi-codegen -config oapi-codegen.yaml ../api/openapi.yaml
	./scripts/generate-unimplemented.sh
	$(GO) generate ./internal/infrastructure/...

# 生成し直しても差分が出ないこと（契約を変えて generate を忘れていない）を確かめる。
check-generated:
	@$(MAKE) generate
	@git diff --exit-code --stat -- internal/presentation/openapi internal/infrastructure/identity/ent \
		|| (echo "generated code is stale: run 'make -C backend generate' and commit"; exit 1)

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
