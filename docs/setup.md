# 開発環境のセットアップ

この手順でローカルの依存解決・lint・型検査・Go のビルドを確認する。
実機の配置は [インフラ構成](architecture/infrastructure.md)、通信経路は [ネットワーク構成](architecture/network.md)を参照する。

## 必要なツール

| ツール | バージョン | 用途 |
| --- | --- | --- |
| Git | 使用中の安定版 | ソースの取得と変更管理 |
| Node.js | 26 | Frontend / E2E と共通開発ツール |
| pnpm | 12.23.0 | workspace の依存解決 |
| Go | 1.27.4 以上 | Backend のビルドと検証 |
| golangci-lint | 2.15.0 | Go の lint と整形 |
| GNU Make | 使用中の安定版 | Backend とルートの共通コマンド |

版の正本は、Node.js が `.node-version`、pnpm が `package.json` の `packageManager`、Go が `backend/go.mod`、golangci-lint が `backend/makefile` の `GOLANGCI_LINT_VERSION`。CI も同じ値を読む。

[mise](https://mise.jdx.dev/) を使うと、Git と Make 以外はルートの `mise.toml` の版でまとめて入る。
`mise install` は入れるだけで PATH には通さない。先に、使っているシェルの設定ファイルに mise を有効にする1行を足す（[公式の手順](https://mise.jdx.dev/getting-started.html#activate-mise)）。

```sh
# zsh の場合。bash なら ~/.bashrc に mise activate bash を足す。
echo 'eval "$(mise activate zsh)"' >> ~/.zshrc
exec zsh
```

その後、リポジトリのルートで入れて、`mise.toml` の版が使われていることを確かめる。

```sh
mise trust
mise install
node --version   # v26 系
pnpm --version   # 12.23.0
```

Windows は各ツールの実行ファイルを PATH に通す。GNU Make は MSYS2 等で用意する。
Biome・TypeScript 7・dependency-cruiser・SWC・Playwright は `pnpm install` でリポジトリ固有の固定バージョンを導入する。
Node のメジャーバージョンはルートの `.node-version` と `package.json` の engines に揃える。
Go の選択版は `go -C backend version` で確認する。1.27.4 より古い版は `backend/go.mod` が拒否するため、1.27 系の最新 patch を使う。
SWC の native cache でアクセス権のエラーが出る Windows 環境では、同じ PowerShell で次を設定してからインストールする。

```powershell
$env:SWC_NATIVE_BINDING_CACHE = Join-Path $env:USERPROFILE '.peppesteak-swc-cache'
```

設定ファイルの役割は [開発ツール](tooling.md)を参照する。

## 初回の確認

リポジトリのルートで実行する。

```sh
node --version
pnpm --version
go -C backend version
golangci-lint version
make --version
pnpm install --frozen-lockfile
pnpm run check
pnpm run build
```

依存はルートの `pnpm-lock.yaml` で固定する。frontend / e2e に個別の lockfile を作らない。
`check` は Biome、DDD の依存制約、Go の設定・整形・lint、TypeScript の型、Go のビルド可能性を確認する。
出力される deprecated linter の案内は golangci-lint の診断で、コードの lint 違反はエラーとして扱う。

## 日々の開発

```sh
pnpm run format
pnpm run check
```

Go 側だけは `make -C backend check`、Frontend 側だけは `pnpm --filter @peppesteak/frontend typecheck` で確認する。
コードの追加は [DDD 方針](../AGENTS.md#backendworker-の-ddd-と-frontend-の構成)に従う。
新しい外部ライブラリは利用する package に追加し、lockfile を更新する。

## 手元で動かす

画面だけを確かめるときは、Backend なしで API の応答例を返すモックで起動する。`http://127.0.0.1:5173/console/` を開き、右下で「借り手」「貸し手」を切り替える。

```sh
pnpm -F frontend dev:mock
```

Backend と合わせて動かすときは、2つの端末で次を実行し、同じ URL を開く。`-dev-auth` で開発用の利用者（dev-owner / dev-alice / dev-bob）でログインできる。データは `backend/data/peppesteak.db` に保存される。

```sh
# 端末1: Backend（127.0.0.1:8080）
cd backend && go run ./cmd/PeppeSteak -dev-auth -allowed-origin http://127.0.0.1:5173
# 端末2: Frontend（/api と /dev を Backend へ転送する）
pnpm -F frontend dev
```

API を直接試す例は `backend/requests.http` にある。

## 実装を始める前の未決事項

実装に必要な未決事項は [事実・決定・未決事項の索引](decisions.md) から GitHub Issue #23（UI・ルーティング・DB）、#25（E2E・CI・開発用 adapter）などを確認する。
環境変数が必要になったら一覧と `.env.example` を追加する。

本物の token・秘密鍵・認証状態は Git に登録しない。

## E2E

`pnpm run test:e2e` で実行する。画面操作を含むテストには Chromium が必要なので、初回だけ `pnpm --filter @peppesteak/e2e exec playwright install chromium` を実行する。対象と仕組みは [E2E](../e2e/README.md)を参照する。
