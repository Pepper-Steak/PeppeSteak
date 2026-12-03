# 開発環境のセットアップ

この手順では、ローカルで依存関係を導入し、検査と開発サーバーの起動を行う。実機の配置は [インフラ構成](architecture/infrastructure.md)を参照する。

## 必要なツール

| ツール | 推奨バージョン | 確認 | 根拠・用途 |
| --- | --- | --- | --- |
| Git | 安定版 | `git --version` | ソースの取得と変更管理 |
| Node.js | 26 系 | `node --version` | `.node-version` と `package.json` の engines |
| pnpm | 12.23.0 | `pnpm --version` | `package.json` の `packageManager`。engines の下限は 12.9.1 |
| Go | 1.27.4 以上の 1.27 系 | `go -C backend version` | `backend/go.mod`。Go は必要に応じてツールチェーンを取得する |
| golangci-lint | 2.15.0 | `golangci-lint version` | `backend/makefile` の推奨版。Go の lint と整形 |
| GNU Make | 安定版 | `make --version` | Backend のコマンド |

Git、Node.js、Go、GNU Make、POSIX シェルと `diff` などのコマンドを用意する。pnpm は例えば `npm install --global pnpm@12.23.0` で導入できる。Node.js 25 以降は Corepack が標準同梱されないため、Corepack を使う場合は別途用意する（[Node.js の説明](https://nodejs.org/download/release/v25.8.0/docs/api/corepack.html)）。golangci-lint は [公式のインストール手順](https://golangci-lint.run/docs/welcome/install/)を参照する。Biome、TypeScript、Playwright などは次の `pnpm install` で導入される。

バージョン管理ツールは必須にしていない。既存の環境や管理方法を使い、上の確認コマンドで揃える。mise をすでに使っている場合は、例えば `mise x node@26 pnpm@12.23.0 go@1.27.4 golangci-lint@2.15.0 -- pnpm run check` のように、そのコマンドだけで版を選べる。チーム全員の環境は未確認のため、ツールの統一は各メンバーの環境を確認してから決める。

### Windows

以下の手順は macOS / Linux のシェルを前提とする。Windows では Make に加えシェルスクリプトや Unix コマンドが必要なため、WSL 2 の Linux 環境を推奨する。PowerShell で `wsl --install` を実行し、再起動後に Ubuntu を開く。以降のツールの導入とコマンドは Ubuntu 側で行う。リポジトリも Linux 側のホームディレクトリに置くとよい。詳細は [Microsoft の WSL 開発環境手順](https://learn.microsoft.com/en-us/windows/wsl/setup/environment)を参照する。Windows ネイティブの PowerShell / MSYS2 での全手順は未検証。

## 初回の確認

リポジトリのルート（`package.json` がある場所）で実行する。

```sh
git --version
node --version
pnpm --version
go -C backend version
golangci-lint version
make --version
pnpm install --frozen-lockfile
pnpm run check
pnpm run build
```

`install` はルートの lockfile に従い workspace の依存を導入する。`check` が成功すると、生成物の一致、lint、型検査、Frontend と Backend のテストが通る。`build` は Frontend をビルドして Backend に埋め込み、`backend/bin/PeppeSteak` を作る。埋め込み先の `backend/internal/presentation/console/web/dist` はビルド時に上書きされる。これらの成功だけでは実機やブラウザーでの動作は確認できない。

`pnpm run test:e2e` は別途実行する。Frontend と Backend をビルドし、一時 DB とポートで Backend を起動して公開 API を検証する。ブラウザーのインストールは不要。対象は [E2E](../e2e/README.md)を参照する。

## 開発サーバーとログイン

リポジトリのルートで、2つのターミナルを使う。

```sh
# ターミナル1: Backend。初回起動時に backend/data/peppesteak.db を作成する
go -C backend run ./cmd/PeppeSteak -dev-auth -allowed-origin http://127.0.0.1:5173
```

```sh
# ターミナル2: Frontend
pnpm -F frontend dev
```

Backend に `application started`、Frontend に URL が表示されたら、ブラウザーで `http://127.0.0.1:5173/console/` を開く。開発者ツールのコンソールで次を実行し、レスポンスが `ok: true` であることを確認してからページを再読み込みする。

```js
await fetch('/dev/login/dev-alice', { method: 'POST' })
```

`dev-alice` は開発用の借り手、`dev-owner` は貸し手。開発ログインは誰でも指定したユーザーとしてログインできるため、ローカル開発だけで使う。`localhost` ではなく `127.0.0.1` を使う。終了するときは両方のターミナルで Ctrl+C を押す。DB は停止後も残る。

## よくあるエラー

- `command not found` / `No version is set for shim`: 対象ツールのインストールと PATH、バージョン管理ツールの選択版を確認する。mise の場合は上の `mise x` を使える。WSL では Linux 側にツールを用意する。
- Go のバージョン不足やツールチェーンの取得失敗: `go -C backend version` とネットワークを確認する。自動取得できない場合は Go 1.27.4 以上の 1.27 系を用意する。
- `address already in use`、または Vite が別のポートを表示する: 8080 と 5173 を使う他のプロセスを停止して再起動する。Backend の許可 Origin はポートも含めて一致する必要がある。
- ログインが失敗する: 両サーバーの起動、URL が `127.0.0.1:5173` であること、Backend の `-dev-auth` と `-allowed-origin` を確認する。ブラウザーのコンソールで実行する。
- 生成物の差分で `check` が失敗する: エラーに表示された生成コマンドを実行し、生成された差分を確認する。`check` 自体も生成処理を実行する。
- SWC の native cache で権限エラーが出る: 書き込み可能なディレクトリを `SWC_NATIVE_BINDING_CACHE` に指定して再実行する。Windows ネイティブの PowerShell では `$env:SWC_NATIVE_BINDING_CACHE = Join-Path $env:USERPROFILE '.peppesteak-swc-cache'` のように同じターミナルで設定する。

## 日々の開発

`pnpm run format` はファイルを書き換える。変更後は `pnpm run check` と `git diff` で確認する。Go 側だけなら `make -C backend check`、Frontend の型だけなら `pnpm -F frontend typecheck` を使う。コードの追加は [DDD 方針](architecture/ddd.md)に従う。本物の token・秘密鍵・認証状態は Git に登録しない。
