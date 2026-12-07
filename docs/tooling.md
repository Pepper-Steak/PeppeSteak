# 開発ツール

## lint の方針

D-14（[ADR](adr/d-14.md)）に従う。

1. 全ルールを有効にし、違反はコードを直す。
2. 避けられない箇所だけ、ルールを指定し理由を書いて抑制する（`//nolint:<linter> // 理由`、`// biome-ignore <rule>: 理由`）。
3. 同じルールの抑制が増えたら、PR で理由を示して設定で無効化してよい。

ルールの無効化・調整と対象外のファイルの理由は、設定ファイルのコメントに書く。設定はこの方針の範囲で変えてよい。

## 既知の課題

- depguard の deny は import path の前方一致なので、`net` を拒否すると `net/netip`、`log` を拒否すると `log/slog` まで拒否する。IP 割当の Value Object には `net/netip` が要るため、`net/http` など具体的な package に絞る。domain では `log/slog` を使わず、application では注入した `*slog.Logger` を使う（D-76）。

## 設定ファイル

| ファイル | 担当 |
| --- | --- |
| `mise.toml` | 開発に使う Node.js、pnpm、Go、golangci-lint の選択版と任意の mise 設定 |
| `package.json` | 依存とコマンド。workspace と lockfile はルートに1つ |
| `tools/api/package.json` | 型生成 CLI を TypeScript 5 で固定し、ルートの TypeScript 7 と分ける |
| `api/openapi.yaml` | API の契約の正本（D-90） |
| `frontend/src/presentation/ui/tokens/tokens.json` | デザインの値の正本。`generate:tokens` が CSS と型を生成し、`lint:design` が検査する |
| `biome.jsonc` | 全ルールの有効化。子の `biome.jsonc` は実行環境の違いだけを扱う |
| `.dependency-cruiser.json` | Frontend と E2E の依存方向 |
| `scripts/tsconfig.json` | 開発用スクリプト（`.mts`）の型検査。ビルドせず Node の型除去で実行するため、`erasableSyntaxOnly` で変換が要る構文を禁じる |
| `backend/golangci.yml` | Go の全リンターと DDD の import 制約 |
| `.github/workflows/` | Discord への通知、Claude Code、資料の索引の検査 |

開発ツールの共通の選択版は `mise.toml`、パッケージの依存関係は `package.json`・`pnpm-lock.yaml`・`backend/go.mod` が定める。mise の利用は任意。導入方法は [セットアップ](setup.md)。

## Biome

- nursery 以外の7群は `"error"` で全ルールが有効になる。nursery のうち domain に属するルールは群の指定では有効にならないため、スキーマの `$defs.Nursery` の全ルールを名前で並べる。版を上げたら、この一覧と domain をスキーマから作り直す。
- Markdown は整形しない。表は桁をそろえない最小の形で書く。

## 依存方向の検査

dependency-cruiser の SWC parser で解析し、TypeScript 7 の compiler API は使わない（[ADR](adr/2026-11-20-frontend-react-vite.md)）。SWC parser は非推奨なので、dependency-cruiser を上げるときに対応を確かめる。`enhancedResolveOptions` は、`exports` だけで公開する React Router を解決するために指定する。

## GitHub Actions のスクリプト

`.github/scripts` の `.ts` は、`actions/github-script` が Node の型除去でそのまま読み込む。ビルドしないため、`erasableSyntaxOnly` で変換が要る構文を禁じ、パッケージからは `import type` で型だけを読む。

## コマンド

```sh
pnpm install --frozen-lockfile
pnpm run check   # 生成物の差分、lint、型検査、Frontend と Go のテスト
pnpm run format
```

- 開発サーバーは、Backend を `-dev-auth -allowed-origin http://127.0.0.1:5173` で起動してから `pnpm -F frontend dev` で起動し、`http://127.0.0.1:5173/console/` を開く（部品の一覧は `/console/_ui`）。開発ログインの手順は [フロントエンド](architecture/frontend.md#構成)。
- 画面を埋め込んだ実行用のバイナリは `pnpm run build`（フロントエンド、Backend の順）で作る。
- Go だけなら `make -C backend check`。
- E2E は `check` に含まれない。実行は `pnpm run test:e2e`（[E2E](../e2e/README.md)）。

## Claude Code の GitHub Actions

Claude GitHub App（`claude[bot]`）として動く。細かい挙動は各 workflow のコメントに書く。
Claude Code の設定は `.github/claude/settings.json`、レビューの手順は `.github/claude/review.md` で両方の workflow に揃える。どちらも既定のブランチから読むため、変更はマージしてから効く。

- `claude-code-review.yml`: プルリクを自動でレビューする。観点は `AGENTS.md` と [レビューの観点](lead-guide.md#8-レビューの観点)。
- `claude.yml`: `@claude` で呼び出す。書き込み権限のある人だけが起動できる。
- 認証は秘密情報 `CLAUDE_CODE_OAUTH_TOKEN`（`claude setup-token` で作り、1年で切れる）。トークンを作った人のサブスクリプションの利用枠を使い、月額の API クレジットは使えない。
- workflow を変えるプルリクでは、マージするまでその workflow は動かない。止まった実行のチェックは成功と表示される。
