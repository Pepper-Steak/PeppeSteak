# Go 固有の操作。make -C backend <target> でルートからも実行できる。
.DEFAULT_GOAL := help

GO ?= go
GOLANGCI_LINT ?= golangci-lint
GOLANGCI_LINT_VERSION := 2.14.0

.PHONY: help check lint lint-config lint-format format test build run

help:
	@echo "check        Validate config, lint, formatting and tests"
	@echo "lint         All linters and read-only formatting check"
	@echo "format       Format all Go sources"
	@echo "test         Run Go tests"
	@echo "build        Build bin/PeppeSteak"
	@echo "run          Run the composition-root skeleton"

check: lint test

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
