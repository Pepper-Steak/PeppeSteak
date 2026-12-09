#!/bin/sh
# 画面を静的配信にして、API を契約から作った応答に差し替えて撮る。Backend は起動しない。
set -eu

script_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
e2e_dir=$(CDPATH= cd -- "$script_dir/.." && pwd)
repo_dir=$(CDPATH= cd -- "$e2e_dir/.." && pwd)
temporary_dir=$(mktemp -d "${TMPDIR:-/tmp}/peppesteak-visual.XXXXXX")
preview_pid=

cleanup() {
	if [ -n "$preview_pid" ]; then
		kill -TERM "$preview_pid" 2>/dev/null || true
		wait "$preview_pid" 2>/dev/null || true
	fi
	rm -rf "$temporary_dir"
}

trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

port=$(node -e 'const net = require("node:net"); const server = net.createServer(); server.listen(0, "127.0.0.1", () => { const address = server.address(); if (address && typeof address !== "string") console.log(address.port); server.close(); });')

# Backend に埋め込むディレクトリを上書きしないよう、出力先を分ける。
pnpm --dir "$repo_dir/frontend" exec vite build --outDir "$temporary_dir/dist" --emptyOutDir
pnpm --dir "$repo_dir/frontend" exec vite preview --outDir "$temporary_dir/dist" --host 127.0.0.1 --port "$port" --strictPort \
	>"$temporary_dir/preview.log" 2>&1 &
preview_pid=$!

attempt=0
until curl -fs "http://127.0.0.1:$port/console/" >/dev/null 2>&1; do
	attempt=$((attempt + 1))
	if [ "$attempt" -gt 50 ]; then
		cat "$temporary_dir/preview.log" >&2
		exit 1
	fi
	sleep 0.2
done

cd "$e2e_dir"
rm -rf visual-results
status=0
VISUAL_BASE_URL="http://127.0.0.1:$port" pnpm exec playwright test --config playwright.visual.config.ts "$@" || status=$?
# 失敗しても、撮れた分のレポートは出す。
node visual/report.ts || true
exit "$status"
