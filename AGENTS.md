# PeppeSteak の開発指針

## このリポジトリ

目的と完成条件は `docs/PRD.md`、設計は `docs/architecture/` を参照する。
事実は `docs/facts/` の対象別ファイル、決定は `docs/adr/` の1決定1ファイル、未決事項・課題・作業・不具合は GitHub Issues を正本とする。
`docs/decisions.md` は索引として生成する。内容を直接編集せず、`pnpm run docs:index` で更新し、`pnpm run docs:index:check` で差分を確認する。
AI が資料を参照するときは、このファイルの指針を確認した後、`docs/catalog.json` から関連する事実・ADRのパスを探し、リンク先を正本として読む。未決事項の本文や状態はカタログから推測せず、GitHub Issue を `gh issue view <番号>` などで確認する。カタログは参照先だけを持つ生成物であり、本文や状態の正本ではない。
既存の F-xx / D-xx は移行前の参照を保つため維持する。新しい事実は対象ファイル内の見出し、新しい決定は `YYYY-MM-DD-<slug>.md`、課題は GitHub Issue 番号で参照し、連番 ID を新しく割り当てない。
既存の Q-xx は移行先 Issue のタイトルと索引に旧 ID として残し、文書や API からは GitHub Issue 番号（`#123`）で参照する。決定が変わる場合は新しい ADR を追加し、旧 ADR の状態を「置換済み」にして新しい ADR へリンクする。
既存の未コミット変更を保持し、製品機能や実機構成の未決事項を実装済みと記載しない。

## Backend・Worker の DDD と Frontend の構成

Backend・Frontend・Worker・テストに同じコンテキスト名を使う。Backend と Worker は DDD の層分けを維持する。Frontend は [機能ごとの構成の ADR](docs/adr/2026-12-13-frontend-feature-structure.md) に従い、層ではなく機能ごとにまとめる。

- identity / lending / compute / publication を初期の境界づけられたコンテキストとする。
- Backend と Worker では各層の下をコンテキストで分け、`domain/<context>` などに配置する。Frontend は `features/<context>/` を使い、identity / lending / compute / publication の用語を揃える。
- Backend と Worker では Entity・Value Object・集約が不変条件と有効な状態遷移を守る。入力チェックだけに依存しない。
- Backend と Worker では集約の内部を外部から自由に書き換えない。IDで参照し、他の集約を丸ごと保持しない。
- Backend と Worker の domain は標準ライブラリの純粋な処理と同じコンテキストの domain にのみ依存する。
- Backend と Worker の application はユースケース、対象単位の認可、トランザクション境界、必要な port を定義する。
- Backend と Worker の presentation は HTTP / DTO の変換を担当し、application 経由で操作する。Frontend は Container / Presentational とし、詳細は画面実装の節と ADR に従う。
- Backend と Worker の infrastructure は port の実装と外部製品の型をドメイン用の値へ変換する。
- Backend と Worker では外部 SDK、SQL、HTTP、環境変数、秘密情報を domain/application に持ち込まない。Frontend の依存ルールは構成 ADR に従う。
- Backend と Worker は各実行入口で依存を組み立てる。サービスロケータ、グローバル状態、init の副作用を使わない。
- Backend と Worker のコンテキスト間は公開した application の契約やイベントで接続し、他の domain の内部を直接使わない。
- Backend と Worker の非同期処理は application の process manager として実装する。外部 API は DB transaction と分離する。
- Frontend の業務に関わる処理は `features/<context>/` に置き、`lib/` には業務と無関係な汎用処理だけを置く。認可・上限の最終判定は Backend が担う。
- E2E は利用者の操作と公開 API で検証し、製品内部の package を import しない。
- 汎用の utils / services / models に業務ルールを集めない。業務ルールは Backend / Worker では各コンテキストに、Frontend では `features/<context>/` に置く。

## 画面の実装

画面を作るときは、次の順に読む。モックの値や仮のデータをそのまま写さない。

1. `docs/architecture/screens.md`（画面ごとの状態と API。仕様の正本）
2. `docs/architecture/ui-guidelines.md`（見た目と振る舞いの決まり）
3. `docs/design/README.md`（モックとデザインシステムの読み方）
4. `docs/architecture/frontend.md` の「実装の方針」と `docs/adr/2026-11-20-frontend-react-vite.md`

- 画面はコンテナ・プレゼンテーションパターンで分ける（`docs/architecture/frontend.md` の「コンテナとプレゼンテーショナル部品」）。コンテナ（`<画面>Container.tsx`）が取得・ユースケース・ルーティングを扱い、プレゼンテーショナル部品（`<画面>Presentational.tsx`）は props だけから描く。状態ごとのテストはプレゼンテーショナル部品に props を渡して行う。
- 画面は共通 UI 部品で組む。配置は `frontend/src/components/ui/`、決まりは `frontend/src/components/ui/README.md`。見本は開発サーバーの `/console/_ui`（詳細は[構成 ADR](docs/adr/2026-12-13-frontend-feature-structure.md)）。
- 色・文字・余白は役割のトークン（`var(--accent)` など）で書く。値の正本は `frontend/src/components/ui/tokens/tokens.json` で、`docs/design/system/` の値は写さない。インラインの `style` と値の直書きはしない（`pnpm run lint:design`）。
- 部品が足りないときは、画面の中で作らず共通 UI 部品に足すか、Issue でデザイン担当に知らせる。共通 UI 部品は `components/ui/` に置く。
- `screens.md` の `設定名: 値` は、画面がとりうる状態の一覧。状態ごとに表示を作り、テストで確かめる。
- 「API なし」の機能と、`ui-guidelines.md` の「まだ決まっていないこと」は実装済みとして扱わない。
- 仕様とモックが食い違うときは仕様を優先し、Issue で知らせる。

## 開発ツール

pnpm workspace の依存解決と lockfile はルートに一本化する。
Biome はルートの共通設定を子設定で継承し、各子設定は実行環境の違いだけを扱う。

Biome の nursery を含む全ルールを error、golangci-lint は全リンターを有効にする。
違反はルールの無効化やインライン抑制ではなく、コードを直して解消する。
コードの性質上避けられない箇所に限り、理由を書いた `//nolint:<linter> // 理由` や `biome-ignore` を許可する。
同じルールの抑制が多くなった場合は、PR で理由を示してルールごとの無効化を許可する。
設定は現在たたき台であり、上記の範囲で変更してよい。詳細は `docs/tooling.md`。
設定更新時は公式の最新安定版・スキーマを確認し、バージョン・lockfile・設計資料を揃える。
DDD の依存方向は dependency-cruiser と depguard でも検証する。
これらで表現できない集約境界・認可・不変条件は設計レビューと振る舞いのテストで確認する。

## 変更後の確認

`pnpm install --frozen-lockfile` の後、`pnpm run check` を実行する。
Backend と Worker では業務ルールを domain、認可・競合・冪等性を application、外部製品の変換を infrastructure で検証する。Frontend では機能内の純粋な関数、Container の API 操作、Presentation の表示をそれぞれ確かめる。
実装された利用の流れには E2E を追加する。未実装機能を検証済みとしない。
実機の検証には専用の VM・利用者・公開名を使い、既存の個人用 VM を対象に含めない。
