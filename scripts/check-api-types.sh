#!/bin/sh
set -eu

generated_file=frontend/src/infrastructure/api/schema.gen.ts
before=$(mktemp)
trap 'rm -f "$before"' EXIT

cp "$generated_file" "$before"
pnpm run generate:api

if ! cmp -s "$before" "$generated_file"; then
	echo "OpenAPI TypeScript types changed; run 'pnpm run generate:api' and review the diff" >&2
	exit 1
fi
