# ルートは各ツールの共通入口。Go 固有の処理は backend/makefile に委譲する。
.DEFAULT_GOAL := help

.PHONY: help install check lint typecheck format test test-backend test-e2e build

help:
	@echo "install      Install workspace dependencies"
	@echo "check        Lint, architecture, typecheck and backend tests"
	@echo "lint         Biome, DDD boundaries and golangci-lint"
	@echo "typecheck    Frontend, E2E and GitHub Actions script TypeScript"
	@echo "format       Format TypeScript/JSON and Go"
	@echo "test         Backend and E2E tests (E2E requires a running application)"
	@echo "build        Build the frontend, then the backend binary with it embedded"

install:
	pnpm install --frozen-lockfile

check:
	pnpm run check

lint:
	pnpm run lint

typecheck:
	pnpm run typecheck

format:
	pnpm run format

test:
	pnpm run test

test-backend:
	$(MAKE) -C backend test

test-e2e:
	pnpm run test:e2e

build:
	pnpm run build:frontend
	$(MAKE) -C backend build
