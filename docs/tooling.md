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

版の正本は `package.json`・`pnpm-lock.yaml`・`backend/go.mod`。それ以外に入れるツールは [セットアップ](setup.md)。
`tools/api/package.json` は、型生成 CLI を TypeScript 5 で固定し、ルートの TypeScript 7 と分ける。

Go の SQL query は sqlc v1.31.1 で型付きコードを生成する。設定は `backend/sqlc.yaml`、生成確認は `make -C backend check-generated` で行う。schema 入力は番号付き SQL migration を実際の runner で再生して生成する。適用済み migration は編集しない。

## Biome

- nursery 以外の7群は `"error"` で全ルールが有効になる。nursery のうち domain に属するルールは群の指定では有効にならないため、スキーマの `$defs.Nursery` の全ルールを名前で並べる。版を上げたら、この一覧と domain をスキーマから作り直す。
- Markdown は整形しない。表は桁をそろえない最小の形で書く。
- nursery の `noUndeclaredCustomProperties` は遅すぎるため止め、同じ検査を `lint:design`（`scripts/design/check-raw-values.mts`）で行う。理由は `biome.jsonc` のコメントに書く。

## 依存方向の検査

dependency-cruiser の SWC parser で解析し、TypeScript 7 の compiler API は使わない（[React/Vite ADR](adr/2026-11-20-frontend-react-vite.md)）。SWC parser は非推奨なので、dependency-cruiser を上げるときに対応を確かめる。`enhancedResolveOptions` は、`exports` だけで公開する React Router を解決するために指定する。Frontend の構成と依存ルールは[機能ごとの構成 ADR](adr/2026-12-13-frontend-feature-structure.md)に従う。`api/` から機能やアプリ枠への import、プレゼンテーショナル部品の取得処理への import、他コンテキストの内部への直接 import を依存検査で禁止する。画面は共通のページ枠とエラー表示を `shell/` から参照し、`app/` への依存を禁止する。

## ビルドしないスクリプト

`scripts/` の `.mts` と `.github/scripts` の `.ts` は、ビルドせずに Node の型除去で実行する（`.github/scripts` は `actions/github-script` が読み込む）。そのため `erasableSyntaxOnly` で変換が要る構文を禁じ、`.github/scripts` はパッケージから `import type` で型だけを読む。

## コマンド

- 開発サーバーは、Backend を `-dev-auth -allowed-origin http://127.0.0.1:5173` で起動してから `pnpm -F frontend dev` で起動し、`http://127.0.0.1:5173/console/` を開く（部品の一覧は `/console/_ui`）。開発ログインの手順は [フロントエンド](architecture/frontend.md#構成)。
- 画面を埋め込んだ実行用のバイナリは `pnpm run build`（フロントエンド、Backend の順）で作る。
- `pnpm run check` は `check:web`（Go 以外）と `check:go`（`make -C backend check`）を順に実行する。CI はこれらを別のジョブで並列に走らせる。
- Go だけなら `pnpm run check:go`（`make -C backend check`）。
- E2E は `check` に含まれない。実行は `pnpm run test:e2e`（[E2E](../e2e/README.md)）。
- 画面の状態ごとのスクリーンショットも `check` に含まれない。実行は `pnpm run test:visual`（[E2E](../e2e/README.md) の「画面のスクリーンショット」）。

## Git のフック

main はマージではなく rebase で取り込む。GitHub の Update branch では「Update with rebase」を選ぶ。
`pnpm install` の `prepare` が `core.hooksPath` を `.githooks` にし、main を取り込むマージコミットを拒否する。`.git/hooks` は使われなくなる。

## Claude Code の GitHub Actions

Claude GitHub App（`claude[bot]`）として動く。細かい挙動は各 workflow のコメントに書く。
Claude Code の設定は `.github/claude/settings.json`、レビューの手順は `.github/claude/review.md` で両方の workflow に揃える。どちらも既定のブランチから読むため、変更はマージしてから効く。

- `claude-code-review.yml`: プルリクを自動でレビューする。観点は `AGENTS.md` と [レビューの観点](lead-guide.md#5-レビューの観点)。
- `claude.yml`: `@claude` で呼び出す。書き込み権限のある人だけが起動できる。
- 認証は秘密情報 `CLAUDE_CODE_OAUTH_TOKEN`（`claude setup-token` で作り、1年で切れる）。トークンを作った人のサブスクリプションの利用枠を使い、月額の API クレジットは使えない。
- workflow を変えるプルリクでは、マージするまでその workflow は動かない。止まった実行のチェックは成功と表示される。
