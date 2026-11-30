# 開発ツールのたたき台

## lint の方針

D-14（[ADR](adr/d-14.md)）に従う。

1. 全ルールを有効にし、違反はコードを直して解消する。ルールの無効化とインライン抑制は原則として使わない。
2. コードの性質上避けられない箇所に限り、抑制を許す。対象のルールを指定し、理由を書く（`//nolint:<linter> // 理由`、`// biome-ignore <rule>: 理由`）。
3. 同じルールの抑制が増えた場合は、PR で理由を示したうえで、そのルールを設定で無効化してよい。

現在の設定はたたき台であり、この方針の範囲で変更してよい。変更するときはこの資料も更新する。

## 既知の課題

設定はまだ変更していない。実装を始めるまでに対応する。

- depguard の deny は import path の前方一致で判定される。そのため domain と application で `net` を拒否すると `net/netip` まで、`log` を拒否すると `log/slog` まで拒否される（一時ファイルで確認）。
  - IP 割当の Value Object には `net/netip` が必要。拒否する対象は `net/http` など具体的な package に絞る。
  - domain では `log/slog` を使わず、application では注入した `*slog.Logger` を使う（D-76）。depguard の設定はこれに合わせて変える。
- 生成コード（oapi-codegen と Ent）は標準ヘッダー（`Code generated ... DO NOT EDIT.`）で lint・整形の対象から外している（`exclusions.generated: strict`、2026-10-26）。
  - 手書きの Ent schema と `scripts/` の出力は検査される。生成スクリプトの出力には標準ヘッダーを付ける。
  - `domain`・`application`・`presentation` が Ent を import できないことは depguard の許可リストで担保している。
- `docs/design/mock/` と `docs/design/system/` は claude.ai のモックとデザインシステムの写しで、デザインツールの書き方を含むため Biome の対象から外す。写しを直接直さず、正本を直してから写し直す（[画面の見本](design/README.md)）。

## 2026-11-23 に変更した Biome と依存方向の検査の設定

管理画面に React と Vite を入れたとき（[ADR](adr/2026-11-20-frontend-react-vite.md)）に、次のとおり変えた。

| 変更                                                                                                     | 理由                                                                                                                                                                                       |
| -------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| domains の astro・drizzle・next・qwik・reactNative・solid・svelte・tailwind・turborepo・vue を `none` に | React と同時に有効にすると、Solid・Qwik のルール（props の分割代入の禁止、`className` の禁止など）が React の正しい書き方を誤りとする。採用した React だけを残した                         |
| `src/presentation/**` で `noSecrets` のしきい値を 60 に（ルートの `overrides`）                          | 日本語の短い文言（「本文へ移動」など）の誤検知を抑える。しきい値を上げると秘密情報の検出率も下がる。子設定を継承するため、パスは子設定（`frontend/`）からの相対で書く                      |
| `pnpm-lock.yaml` と `*.gen.css` を対象外に                                                               | lockfile は pnpm が書き、生成した CSS は `generate:tokens` が書く。`*.gen.ts` と同じ扱い                                                                                                   |
| dependency-cruiser に `ui-stays-generic` と `catalog-is-dev-only` を追加                                 | 共通部品が画面やユースケースに依存しないこと、部品の一覧を画面から読み込まないことを保つ                                                                                                   |
| dependency-cruiser に `presentational-uses-props-only` を追加（2026-11-24）                              | 画面のプレゼンテーショナル部品（`*Presentational.tsx`）が取得・ユースケース・Router に依存せず、props だけから描くことを保つ（[ADR](adr/2026-11-24-frontend-container-presentational.md)） |
| dependency-cruiser の `enhancedResolveOptions` で `exports` と条件（`module-sync` など）を指定           | `main` を持たず `exports` だけで公開する React Router を解決するため                                                                                                                       |

[PR #60 のレビューでの測定](https://github.com/Pepper-Steak/PeppeSteak/pull/60#discussion_r4703026525)では、Biome 2.6.3 でしきい値を既定の 41 から 60 に上げると、既存コードの誤検知は 102 件から 0 件になった。一方、形式ごとに 20 個のテスト用トークンを置いた結果、60 では GitHub の `ghp_` トークンと JWT を約半数、AWS のシークレットアクセスキー・Stripe トークン・ランダムな英数字列を 25〜30% しか検出しなかった。16 進のキーは検出せず、AWS のアクセスキー ID と Slack トークンは測定した全件を検出した。検出率はこのサンプルでの目安。

Biome 2.6.9 でも、画面の既存コードと形式ごとに20個の新しい合成サンプルで再測定した。しきい値 41 → 60 で画面コードの誤検知は 118 → 0 件、検出数は GitHub トークン型 20 → 11、JWT 型 20 → 20、AWS シークレットキー型 19 → 8、AWS アクセスキー ID 型 20 → 20、Stripe テストトークン型 20 → 3、英数字列 20 → 6、16 進キー型 18 → 0 だった。前回とサンプルが異なるため、版ごとの検出率の比較には使わない。

CSS Modules は使わない。`styles.foo` は TypeScript の `noPropertyAccessFromIndexSignature` と Biome の `useLiteralKeys` が互いに逆の書き方を求め、`import styles from` は `noUnresolvedImports` で落ちるため。代わりに `ps-` で始まるクラスを CSS のカスケードレイヤーに書く（[フロントエンド](architecture/frontend.md#見た目)）。

## 2026-11-30 に golangci-lint を 2.15.0 に更新

公式の最新安定版（2026-10-16 公開）に揃えた。

| 変更                                                                                                 | 理由                                                                                      |
| ---------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------- |
| exhaustive の `check` の `map` を `mapliteral` に                                                    | exhaustive 0.15.0 で改名され、2.15.0 の `config verify` が `map` を不正な値として拒否する |
| 2.15.0 で増えた指摘（errcheck のチャネルからのエラーの受け取り、noctx、wsl_v5 など）をコードで直した | ルールは変えず、`//nolint` も足していない                                                 |

## 2026-10-26 に変更した golangci-lint のルール

最初の API 実装で多数の指摘が出たものだけを、理由を付けて調整した（D-14）。

| 変更                                                                                                | 理由                                                                                                      |
| --------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------- |
| revive `line-length-limit`・`add-constant` を無効化                                                 | 80 桁は golines（100 桁）と矛盾し、数値は mnd・文字列は goconst と重複する（約 380 件）                   |
| revive `cognitive-complexity` 15、`cyclomatic` 15、`function-length` 50/80、cyclop 15、funlen 80/50 | 既定値は入力検証や HTTP の変換には厳しい。複雑なものは分割する                                            |
| revive `max-public-structs` 10                                                                      | application の package はユースケースごとの DTO と port の値を公開し、既定の 5 では identity だけで超える |
| テストで cyclop・funlen・goconst・exhaustruct_v5 と、revive の複雑度系を除外                        | 表形式のテストは長く、同じ文字列を繰り返す                                                                |
| govet `fieldalignment` を無効化                                                                     | 意味のまとまりでフィールドを並べる                                                                        |
| gocritic `hugeParam` を 128 byte に                                                                 | 不変の集約・Value Object は値渡しにする                                                                   |
| iface `unused`・`unusedmethod` を無効化                                                             | 別 package が使う port を未使用と誤判定する                                                               |
| ireturn に `ResponseObject$` を許可                                                                 | oapi-codegen の応答 interface を返す必要がある                                                            |
| wrapcheck で同一 module の package を除外                                                           | 自分たちのエラーは文脈を持つので重ねてラップしない                                                        |
| 非推奨の `exhaustruct`・`wsl` を無効化                                                              | 後継の `*_v5` と二重に報告される                                                                          |
| varnamelen の許可名（`db`・`tx`・`id`・`w`・`r` など）                                              | Go で慣用の短い名前                                                                                       |

`noinlineerr` は無効化せずコードを直した。`err` は宣言して使い回し、shadow しない。

## 設定の役割

| ファイル                                        | 担当                                                                                                                              |
| ----------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------- |
| ルート package.json                             | 共通の Biome / TypeScript / dependency-cruiser / SWC と全体コマンド。`lint:api`（Redocly）も lockfile に固定した CLI を実行する   |
| tools/api/package.json                          | 型生成 CLI を TypeScript 5 とともに独立した workspace に固定する。ルートの TypeScript 7 の型チェックとは依存を分ける              |
| api/openapi.yaml                                | Frontend と Backend の契約の正本（D-90）。`backend/oapi-codegen.yaml` と `generate:api` が入力にする                              |
| .node-version / package.json の engines         | Node.js 26 の指定                                                                                                                 |
| pnpm-workspace.yaml / pnpm-lock.yaml            | frontend・e2e・tools/api・.github/scripts の依存解決と固定。lockfile はルートの一つだけ                                           |
| frontend/package.json                           | ブラウザ側固有の依存と dev / build / test / lint / format / typecheck                                                             |
| frontend/vite.config.ts                         | `/console/` で配信する設定、開発時の `/api` の転送、Vitest（happy-dom）                                                           |
| frontend/src/presentation/ui/tokens/tokens.json | 色・文字・余白などのデザインの値の正本。`generate:tokens` が CSS と TypeScript を生成する                                         |
| scripts/design/                                 | トークンの生成とコントラストの確認（`generate-tokens.mjs`）、値の直書きの検査（`check-raw-values.mjs`）。`lint:design` で実行する |
| e2e/package.json                                | Playwright と Node の型、受入シナリオの実行                                                                                       |
| .github/scripts/package.json                    | GitHub Actions から読み込むスクリプトの型の依存と lint / format / typecheck                                                       |
| ルート biome.json                               | 全ルールの error 化、formatter、Git ignore の利用                                                                                 |
| frontend/biome.json                             | ルートを継承し、ブラウザの global を指定                                                                                          |
| e2e/biome.json                                  | ルートを継承し、受入検証向け domain を明記                                                                                        |
| tsconfig.base.json                              | TypeScript の strict な共通設定                                                                                                   |
| frontend/tsconfig.json                          | DOM の型と Frontend の対象ファイル                                                                                                |
| e2e/tsconfig.json                               | Node の型と E2E の対象ファイル                                                                                                    |
| .github/scripts/tsconfig.json                   | Node の型除去で実行できる構文への制限と、スクリプトの対象ファイル                                                                 |
| .github/workflows/claude-code-review.yml        | Claude Code によるプルリクのレビュー（[プルリクの自動レビュー](#プルリクの自動レビュー)）                                         |
| .github/workflows/claude.yml                    | `@claude` で Claude Code を呼び出す（[`@claude` での呼び出し](#claude-での呼び出し)）                                             |
| .dependency-cruiser.json                        | Frontend と E2E の依存境界                                                                                                        |
| ルート makefile                                 | ワークスペース共通コマンドと Backend への委譲                                                                                     |
| backend/makefile                                | Go の lint / format / test / build / run                                                                                          |
| backend/golangci.yml                            | Go の全リンター、error 出力、DDD の import 制約                                                                                   |
| ルート .gitignore                               | 環境・秘密情報・依存キャッシュ                                                                                                    |
| 各 .gitignore                                   | Frontend の build、Go の binary/DB、E2E の結果と認証状態                                                                          |
| .vscode/settings.json                           | 保存時の整形と正しい lint 設定の参照                                                                                              |
| AGENTS.md / PR template                         | DDD の実装・レビュー基準                                                                                                          |

`.gitkeep` は空ディレクトリを保持するための印。内容を書き込まない。
Node のツールは workspace で共用し、Go は独立した module として管理する。
Backend の実行入口は `backend/cmd/PeppeSteak` に置き、composition root で依存を組み立てる。Frontend と E2E はそれぞれ `frontend/` と `e2e/` に置く。

## バージョンと公式スキーマ

公式リリース・npm registry・スキーマで確認した。

- Biome: 2.6.9。[設定リファレンス](https://biomejs.dev/reference/configuration/)、スキーマはインストール済み CLI の `node_modules/@biomejs/biome/configuration_schema.json` を参照する。
- golangci-lint: 2.15.0。[設定リファレンス](https://golangci-lint.run/docs/configuration/file/)、[固定スキーマ](https://raw.githubusercontent.com/golangci/golangci-lint/v2.15.0/jsonschema/golangci.jsonschema.json)。
- TypeScript: 7.0.2。Playwright: 1.63.0。dependency-cruiser: 18.5.0。SWC: 1.16.13。
- Node.js: 26。pnpm: 12.9.1 を packageManager に固定。
- Go: 1.27.4 以上。`backend/go.mod` の最低要件を1.27.4にし、`GOTOOLCHAIN=auto` では不足時に対応する Go ツールチェーンを選ぶ。更新時は1.27系の最新 patch を最低要件にし、開発とタグからのリリースビルドを揃える。
- GitHub Actions のスクリプト: `actions/github-script` v9（Node 24）。型の依存は `@actions/github` 9.1.0、`@types/node` 24.19.2、`@octokit/openapi-webhooks-types` 12.2.0。
- Claude Code の GitHub Actions: `anthropics/claude-code-action` v1。プルリクのレビューのモデルは `claude-opus-5-5`。[公式の資料](https://code.claude.com/docs/en/github-actions)。

`.github/scripts` の `.ts` は、`actions/github-script` が Node 24 の型除去でそのまま読み込む。ビルドと依存のインストールは行わない。
スクリプトごとにディレクトリを分け（例: `discord-notifications/`）、workflow はその `main.ts` を読み込む。`package.json` と `tsconfig.json` は全スクリプトで共有する。
そのため `erasableSyntaxOnly` で enum など変換が要る構文を禁じ、パッケージからは型だけを `import type` で読み込む。
型の依存は v9 が同梱する `@actions/github` と、実行する Node の系列に合わせる。

Node.js 26 は2026年10月に LTS へ移行する系列として採用する。
[Node.js の公式スケジュール](https://github.com/nodejs/Release/blob/main/schedule.json)を参照する。
型検査には TypeScript 7.0.2 を使い、DDD の依存解析には dependency-cruiser の SWC parser を使う。
TypeScript 7 の compiler API を依存解析ツールから呼び出さず、型だけの import も解析する。
SWC parser を読み込めない場合は Node の `--import` で検査を開始前に失敗させる。
`lint:architecture` では native cache を利用者のホームに置き、既存の `SWC_NATIVE_BINDING_CACHE` の指定を優先する。
pnpm の `shellEmulator` で Windows / POSIX の環境変数指定を揃える。
SWC parser は dependency-cruiser 18.5.0 で提供されるが非推奨のため、同ツールの更新時に対応状況を確認する。
[parser の公式リファレンス](https://github.com/sverweij/dependency-cruiser/blob/v18.5.0/doc/options-reference.md#parser)。
現時点では相対 import と package import を使う。tsconfig の paths を導入するときは、依存解析側の解決設定と型 import の検出も検証する。
子の Biome 設定は `../biome.json` を明示的に継承し、Windows でも同じ親設定を解決する。

Biome は8ルール群をそれぞれ `"error"` にする。
最新スキーマではこの指定だけで各群の全ルールが有効になる。nursery も含める。
`preset: "all"` だけでは nursery が含まれないため、この指定を使う。
E2E は Node.js 上で実行するため、`e2e/biome.json` では Node.js 組み込みモジュール禁止を対象外にし、Playwright とテストのルールを有効にする。Biome 2.6.9 ではルートで Qwik domain を `none` にしても、`e2e/` と `scripts/` の通常の lint で `useQwikValidLexicalScope` が誤検知するため、このルール個別の除外を子設定に残す。
ルールの上書きは lint の方針に従い、子設定ではなくルートで行う。
使用している技術の domain は `all`、使用していない技術は `none` を明示する。

golangci-lint は v2 の `linters.default: all` と `severity.default: error` を使う。
govet / gocritic / revive / staticcheck / testifylint の全チェック指定と、
iface / exhaustive / spancheck の利用可能なチェックも明記する。
廃止済みリンターはツール側の仕様に従う。無効化と抑制は上記の lint の方針に従う。
`exclusions.generated: disable` は生成ファイルの自動除外を止め、生成コードも検査対象にする指定。ルールの無効化ではない。
新しいコードは有効なルールを満たすように実装する。
format は書き換え、lint は読み取りと検査を担当する。

バージョン更新時はスキーマ・依存の固定値・lockfile・この資料を同時に更新する。
ルート設定で全群を error にしているため、新しいルールも同じ群に追加されれば有効になる。
新しい群・domain・コンテキストの追加も確認する。

## 開発コマンド

Node 26、pnpm 12.9.1、Go 1.27.4 以上、golangci-lint 2.15.0、GNU Make を用意する。
Windows は Go の PATH と GNU Make（例: MSYS2）の PATH を通す。

```sh
pnpm install --frozen-lockfile
pnpm run check
pnpm run format
pnpm run build:backend
```

画面を作るときは `pnpm --filter @peppesteak/frontend dev` で開発サーバーを起動し、`http://localhost:5173/console/` を開く。部品の一覧は `/console/_ui`。
`pnpm run check` は Frontend の部品のテスト（Vitest）と `lint:design` も含む。
`make check` も全体の確認入口になる。
`make -C backend check` で Go 側だけ、`pnpm --filter @peppesteak/frontend typecheck` で Frontend だけを確認できる。
golangci-lint の config verify と整形の読み取り検査も lint に含まれる。

受入テストはアプリケーションと spec ができてから `pnpm run test:e2e` で実行する。
現時点の `check` は E2E の lint と型検査までで、製品の受入検証は行わない。
Go の雛形に振る舞いのテストはなく、`go test` はビルド可能性だけを確認する。

## Claude Code の GitHub Actions

Claude GitHub App をリポジトリに入れ、2つの workflow から Claude Code を動かす。どちらも App（`claude[bot]`）として GitHub を操作し、コメント・ブランチ・コミットを作れる。

- 認証には Claude のサブスクリプションの利用枠を使う。`claude setup-token` で作ったトークンを、リポジトリの Actions の秘密情報 `CLAUDE_CODE_OAUTH_TOKEN` に登録する。トークンは1年で切れる。
- どちらの workflow も、起動した人ではなくトークンを作った人の利用枠を使う。その人の Claude・Claude Code の利用と枠を共有する。Max・Ultra・Team プランに付く月額の API クレジットは GitHub Action の実行には使えない（[公式のヘルプ](https://support.claude.com/en/articles/17154008-monthly-api-credits-for-max-and-team-plans)）。
- App の認証は、workflow ファイルが既定ブランチの版と一致しないと実行を止める。workflow を変えるプルリクの中では、マージするまでその workflow は動かない。止まった実行のチェックは成功と表示される。

### プルリクの自動レビュー

`.github/workflows/claude-code-review.yml` が、プルリクを開いたとき・push したとき・下書きを解除したとき・開き直したときに、Claude Code でレビューする。下書きと fork からのプルリクはレビューしない。

- auto モード（`--permission-mode auto`）で動かし、ツールの可否は安全性の判定に任せる。App のトークンは push もできるため、push を止めるのも判定に任せている。
- `--allowedTools` には inline コメントの MCP だけを書く。action はこの MCP を、`--allowedTools` に名前があるときだけ起動する。
- 差分へのコメントは1件ずつ付き、GitHub はそのたびにレビューの送信を送る。Discord には、レビューの送信ごとではなく、実行が終わったときに `discord_notifications.yml` が、その実行で `claude[bot]` が付けた差分へのコメントを1件にまとめて通知する。行に結び付かない指摘のコメントは、ほかのコメントと同じく通知する。
- 同じプルリクのレビューは1件ずつ実行する。push のたびにレビューする。prompt で、これまでの指摘を読んで同じ指摘を繰り返さないよう指示している。
- 観点と書き方は workflow の `prompt` に書く。観点の正本は `AGENTS.md` と [レビューの観点](lead-guide.md#8-レビューの観点) で、prompt はそれらを読ませる。

### `@claude` での呼び出し

`.github/workflows/claude.yml` は、Issue・プルリクのコメント、差分へのコメント、レビュー、Issue の本文・タイトルに `@claude` があると動く。起動できるのは、リポジトリに書き込み権限のある利用者だけ。

- 返信は `claude[bot]` のコメントになり、ほかのコメントと同じく Discord に通知される。この実行で付いた差分へのコメントは通知しない。
