#!/bin/sh
set -eu

script_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
e2e_dir=$(CDPATH= cd -- "$script_dir/.." && pwd)
repo_dir=$(CDPATH= cd -- "$e2e_dir/.." && pwd)
backend_dir="$repo_dir/backend"
temporary_dir=$(mktemp -d "${TMPDIR:-/tmp}/peppesteak-e2e.XXXXXX")
server_pid=

cleanup() {
	if [ -n "$server_pid" ]; then
		kill -TERM "$server_pid" 2>/dev/null || true
		wait "$server_pid" 2>/dev/null || true
	fi
	rm -rf "$temporary_dir"
}

trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

port=$(node -e 'const net = require("node:net"); const server = net.createServer(); server.listen(0, "127.0.0.1", () => { const address = server.address(); if (address && typeof address !== "string") console.log(address.port); server.close(); });')
base_url="http://127.0.0.1:$port"

# バイナリに実際の画面を埋め込むため、Go のビルド前にフロントエンドをビルドする。
pnpm --dir "$repo_dir" run build:frontend

cd "$backend_dir"
go build -o "$temporary_dir/PeppeSteak" ./cmd/PeppeSteak
"$temporary_dir/PeppeSteak" \
	-listen "127.0.0.1:$port" \
	-db "$temporary_dir/e2e.db" \
	-dev-auth \
	-allowed-origin "$base_url" \
	>"$temporary_dir/server.log" 2>&1 &
server_pid=$!

attempt=0
ready=0
while [ "$attempt" -lt 300 ]; do
	status=$(curl --silent --output /dev/null --write-out '%{http_code}' "$base_url/api/v1/me" 2>/dev/null || true)
	if [ "$status" = "401" ]; then
		ready=1
		break
	fi
	if ! kill -0 "$server_pid" 2>/dev/null; then
		cat "$temporary_dir/server.log" >&2
		exit 1
	fi
	sleep 0.1
	attempt=$((attempt + 1))
done

if [ "$ready" -ne 1 ]; then
	cat "$temporary_dir/server.log" >&2
	exit 1
fi

cd "$e2e_dir"
if ! E2E_BASE_URL="$base_url" pnpm exec playwright test tests --forbid-only --trace retain-on-failure; then
	cat "$temporary_dir/server.log" >&2
	exit 1
fi
