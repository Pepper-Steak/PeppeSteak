# 開発環境のセットアップ

この手順では、ローカルで依存関係を導入し、検査と開発サーバーの起動を行う。実機の配置は [インフラ構成](architecture/infrastructure.md)を参照する。

## 必要なツール

| ツール | 確認 | 用途 |
| --- | --- | --- |
| Git | `git --version` | ソースの取得と変更管理 |
| Node.js | `node --version` | Frontend と開発ツール |
| pnpm | `pnpm --version` | workspace の依存解決 |
| Go | `go -C backend version` | Backend のビルドと検証 |
| golangci-lint | `golangci-lint version` | Go の lint と整形 |
| GNU Make | `make --version` | Backend のコマンド |

Git、GNU Make、POSIX シェルと `diff` などのコマンドを用意する。Node.js、pnpm、Go、golangci-lint の共通の選択版は [mise.toml](../mise.toml) を参照し、それぞれ任意の方法で導入して PATH を通す。Biome、TypeScript、Playwright などは `pnpm install` で導入する。

### mise を使う場合

mise は任意のバージョン管理ツール。[mise の公式インストール手順](https://mise.jdx.dev/getting-started.html)に従いインストールし、リポジトリのルートで次を実行する。

```sh
mise trust mise.toml
mise install --locked
mise ls --current
```

`mise trust` は内容を確認したうえで実行する。選択版は `mise ls --current` でも確認できる。`mise.lock` の URL とチェックサムに従ってツールを導入する。対応する配布物のチェックサムが一致しない場合や項目がない場合は `--locked` が失敗する。[mise のシェル設定](https://mise.jdx.dev/getting-started.html)で有効化すると、以下のコマンドをそのまま使える。有効化しない場合は各コマンドに `mise exec --` を付ける。

`mise.toml` の版を変更するときは、`.node-version`、`package.json`、`backend/go.mod`、`backend/makefile` の関連する指定も確認し、必要に応じて揃える。`mise lock --platform linux-x64,linux-arm64,macos-x64,macos-arm64,windows-x64,windows-arm64` で `mise.lock` を更新し、URL とチェックサムの差分を確認する。

### Windows

Windows ネイティブでは Git Bash または MSYS2 の `sh` と Unix コマンド、GNU Make を用意し、PATH から使えることを確認する。mise を使う場合は Windows 用をインストールし、PowerShell または Git Bash で [シェルを有効化](https://mise.jdx.dev/shell-setup.html)できる。以下のコマンドは Git Bash でも実行できる。PowerShell を使う場合も `pnpm run check` が呼ぶ `sh` と GNU Make が PATH に必要。Windows 11 で mise なしの `pnpm run check` と開発サーバー・開発ログインはレビュー時に確認されているが、mise と `--locked` を組み合わせた Windows での実行は未検証。

WSL 2 も選べる。PowerShell で `wsl --install` を実行し、再起動後に Ubuntu を開く。Ubuntu 側に各ツールを導入し、リポジトリも Linux 側に置く。詳細は [Microsoft の WSL 開発環境手順](https://learn.microsoft.com/en-us/windows/wsl/setup/environment)を参照する。

## 初回の確認

リポジトリのルート（`package.json` がある場所）で実行する。

```sh
git --version
node --version
pnpm exec node --version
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

Backend に `application started`、Frontend に URL が表示されたら、ブラウザーで `http://127.0.0.1:5173/console/` を開く。開発者ツールのコンソールで次を実行し、レスポンスが `ok: true` であることを確認する。

```js
await fetch('/dev/login/dev-alice', { method: 'POST' })
await (await fetch('/api/v1/me')).json()
```

2つ目の結果で `id: "dev-alice"` を確認する。

`dev-alice` は開発用の借り手、`dev-owner` は貸し手。開発ログインは誰でも指定したユーザーとしてログインできるため、ローカル開発だけで使う。`localhost` ではなく `127.0.0.1` を使う。終了するときは両方のターミナルで Ctrl+C を押す。DB は停止後も残る。

## よくあるエラー

- `command not found` / `No version is set for shim`: 対象ツールのインストールと PATH、バージョン管理ツールの選択版を確認する。mise を使う場合は `mise install --locked` と `mise ls --current` を確認し、必要に応じて `mise exec --` を付ける。WSL では Linux 側にツールを用意する。
- pnpm 実行時に Node.js のエンジン警告が出る: mise の pnpm は Node.js を内蔵した実行ファイルのため、その Node.js の版について警告が出る場合がある。`node --version` と `pnpm exec node --version` で、コマンドや子プロセスが使う Node.js も確認する。この確認だけでは pnpm 自身に組み込まれた Node.js の版は分からない。
- Go のバージョン不足やツールチェーンの取得失敗: `go -C backend version` とネットワークを確認する。自動取得できない場合は `mise.toml` で指定した Go を用意する。mise を使う場合は `mise install --locked` を再実行する。
- `address already in use`、または Vite が別のポートを表示する: 8080 と 5173 を使う他のプロセスを停止して再起動する。Backend の許可 Origin はポートも含めて一致する必要がある。
- ログインが失敗する: 両サーバーの起動、URL が `127.0.0.1:5173` であること、Backend の `-dev-auth` と `-allowed-origin` を確認する。ブラウザーのコンソールで実行する。
- 生成物の差分で `check` が失敗する: エラーに表示された生成コマンドを実行し、生成された差分を確認する。`check` 自体も生成処理を実行する。
- SWC の native cache で権限エラーが出る: 書き込み可能なディレクトリを `SWC_NATIVE_BINDING_CACHE` に指定して再実行する。Windows ネイティブの PowerShell では `$env:SWC_NATIVE_BINDING_CACHE = Join-Path $env:USERPROFILE '.peppesteak-swc-cache'` のように同じターミナルで設定する。

## 日々の開発

`pnpm run format` はファイルを書き換える。変更後は `pnpm run check` と `git diff` で確認する。Go 側だけなら `make -C backend check`、Frontend の型だけなら `pnpm -F frontend typecheck` を使う。コードの追加は [DDD 方針](architecture/ddd.md)に従う。本物の token・秘密鍵・認証状態は Git に登録しない。
