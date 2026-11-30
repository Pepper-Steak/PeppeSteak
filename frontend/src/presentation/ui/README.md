# 共通部品とデザイントークン

画面は、このフォルダーの部品とトークンだけで組む。見た目の決まりは [UI の決まり](../../../../docs/architecture/ui-guidelines.md)、部品の見本は開発サーバーの `/console/_ui`（部品の一覧）で確かめる。

```sh
pnpm --filter @peppesteak/frontend dev   # http://localhost:5173/console/_ui
```

## トークン（色・文字・余白）

`tokens/tokens.json` が値の正本。CSS の変数と TypeScript の名前は、ここから生成する。

```sh
pnpm run generate:tokens   # tokens.gen.css と tokens.gen.ts を作り直す
pnpm run lint:design       # 生成物が最新か、コントラスト、値の直書きを確かめる
```

色は3段で持つ。画面と部品は、2段目の**役割の名前**だけを使う。

| 段                     | 例                                   | 使う場所                                                           |
| ---------------------- | ------------------------------------ | ------------------------------------------------------------------ |
| 1. 基本の色（palette） | `--neutral-900`、`--orange-700`      | `tokens.json` の中だけ。画面と部品からは参照しない（検査で落ちる） |
| 2. 役割（semantic）    | `--ink`、`--accent`、`--status-warn` | 画面と部品の CSS                                                   |
| 3. 部品の中の変数      | `--button-bg`、`--pill-dot`          | その部品の CSS の中だけ                                            |
- **色を変える**: `tokens.json` の役割の値（`{orange-700}` などの参照）か、基本の色の値を直し、`generate:tokens` を実行する。部品の CSS は直さない。
- **コントラスト**: `tokens.json` の `contrast.pairs` に、文字と地の組と必要な比（本文 4.5、枠線と印 3）を書く。生成のときに計算し、足りなければ失敗する。新しい役割を足したら、組も足す。
- **テーマを足す**: `color.themes` にテーマを足し、役割の `value` をテーマごとの値（`{ "light": "{neutral-900}", "dark": "{neutral-0}" }`）にする。`<html data-theme="dark">` で切り替わる。今は light だけ。
- 余白は `--space-*`、角丸は `--radius-*`、大きさは `--control-height` などの `size`、文字は `--font-size-<役割>`・`--line-height-<役割>`・`--font-weight-<役割>`（役割は page-title、section-title、body、small、figure、code など）。

## 部品

| 部品                               | ファイル        | 使う場面                                                                            |
| ---------------------------------- | --------------- | ----------------------------------------------------------------------------------- |
| AppShell、NavRail                  | `AppShell/`     | メニューと本文の枠。720px 以下でメニューが上の横一列になる                          |
| PageHeader                         | `PageHeader/`   | 画面の見出し。戻り先、持ち主、技術名、主ボタン                                      |
| Section、Card、CardRow             | `Card/`         | 見出し付きのまとまり、白いカード、一覧の行                                          |
| Stack、Row                         | `Stack/`        | 縦に積む、横に並べる（折り返す）                                                    |
| Heading、Text                      | `Text/`         | 見出し（技術名を添える）、本文・補足・数字・コード                                  |
| Button、ButtonLink                 | `Button/`       | 操作。画面の移動は ButtonLink。種類の使い分けは Button.tsx の説明                   |
| StatusPill                         | `StatusPill/`   | 状態（ok・running・warn・error・off）。必ず言葉を出す                               |
| Stepper                            | `Stepper/`      | 時間のかかる処理の段階                                                              |
| UsageBar                           | `UsageBar/`     | 上限に対する使用量                                                                  |
| DateTime                           | `DateTime/`     | `2026-10-19 13:52（10 分前）`。一覧の更新時刻だけ `variant="time"`                  |
| Field、TextInput、Textarea、Select | `Field/`        | ラベル・説明・エラーを入力欄につなぐ。入力欄は Field の `children` の関数で受け取る |
| ChoiceGroup                        | `ChoiceGroup/`  | 用途から選ぶカード                                                                  |
| Switch                             | `Switch/`       | すぐに反映されるオン・オフ                                                          |
| Notice                             | `Notice/`       | 成功（元に戻す付き）・失敗・注意・補足の帯                                          |
| ConfirmPanel                       | `ConfirmPanel/` | 取り消せない操作の確認。段階 3 は `requireName`                                     |
| InfoTip、Term                      | `InfoTip/`      | ⓘ と、本文の中の用語の説明                                                          |
| DataTable                          | `DataTable/`    | 表。720px 以下で1行ずつのカードになる                                               |
| ListState                          | `ListState/`    | 一覧の4状態（読み込み中・0件・失敗・通常）                                          |
| Icon                               | `Icon/`         | Lucide のアイコン（線の太さ 1.8）。意味のあるものだけ `label` を付ける              |
- 部品は業務の意味を持たない。VM や借り手のような言葉と、API の型を入れない（dependency-cruiser の `ui-stays-generic` で、このフォルダーの外を読み込むと落ちる）。業務の意味を持つ部品は、各コンテキストの `presentation/<コンテキスト>/` に置き、ここの部品で組む。画面はコンテナとプレゼンテーショナル部品（`*Presentational.tsx`）に分け、ここの部品はプレゼンテーショナル部品から使う（[フロントエンド](../../../../docs/architecture/frontend.md#コンテナとプレゼンテーショナル部品)）。
- 部品の文言の既定値（「元に戻す」「やめる」など）は、ui-guidelines.md の言葉に合わせてある。

- `NavRail` の `footerInfo` には利用者名などを、`footer` には狭い画面でも使うログアウトなどの操作を渡す。
- `Notice` の `undo` は `tone="success"` で使う。成功・注意・案内の読み上げは、アプリのルートに常設する `StatusAnnouncements` に送る。

## CSS の書き方

- クラスは `ps-<部品>`、`ps-<部品>__<部分>`。種類と状態は `data-*` 属性（`data-variant`、`data-tone`）か ARIA 属性（`aria-pressed`、`aria-busy`）で切り替える。
- 部品の CSS は `@layer ui`、画面の CSS は `@layer screens` に書く。層の順は `tokens, base, ui, screens` なので、画面の CSS が部品より優先される。
- 部品の CSS は、部品のファイルから `import "./Button.css";` で読み込む。CSS Modules は使わない（Biome と TypeScript の厳しい設定と合わないため）。
- 色・大きさ・余白は `var(--…)` で書く。`#fff` や `12px` を直接書かない。px を書けるのは `@media (max-width: 720px)` の条件だけ。
- 向きは論理プロパティ（`padding-inline`、`margin-block-start`、`inline-size`）で書く。
- 画面（`presentation/ui` の外）では `style` 属性を使わない。

## 部品を足す・直すとき

1. `ui/<部品>/<部品>.tsx` と `<部品>.css` を作る（ファイル名は書き出す部品の名前と同じにする）。
2. 部品の一覧（`catalog/UiCatalog.tsx`）に、すべての種類と状態を並べる。
3. 振る舞い（押せない、読み上げ、時間で消える など）に `<部品の名前のケバブケース>.test.tsx` を書く。
4. デザインシステム（claude.ai）にも同じ部品を足し、docs/design/system を写し直す。

## lint で引っかかりやすいこと

- JSX の中に文字を直接書かない（`noJsxLiterals`）。定数にして `{label}` で書く。属性の文字（`label="…"`）はよい。
- 三項演算子を使わない（`noTernary`）。早めの `return` か、表示しないときに `null` を返す小さな部品にする。`cond && <X />` も使わない（`noLeakedRender`）。
- JSX の属性に関数を直接書かない（`noJsxPropsBind`）。部品の中で `const handleClick = …` を作って渡す。
- 書き出し（`export`）はファイルの最後にまとめる（`useExportsLast`）。部品のファイルからは部品と型だけを書き出す。
- 省略できる属性は `?: T | undefined` にする（`exactOptionalPropertyTypes`）。
- 日本語の文字列が「秘密情報」と誤検知されないよう、`src/presentation` では `noSecrets` のしきい値を上げている（ルートの `biome.jsonc`）。
- 真偽値の state は `useState<boolean>(false)` と型を書く（`useStrictBooleanExpressions`）。Biome は `useState` の型引数を推論できず、書かないと型が定まらない値として扱う。
- `useRef` の変数は `…Ref`、`useId` の変数は `…Id` で終わる名前にする（`useReactNamingConvention`）。
- `ps-visually-hidden` など `base/base.css` のクラスを使う部品は、`base/base.css` を読み込む（`noUndeclaredClasses`）。ただし `StatusAnnouncements` は読み込まない。`App.tsx` が `tokens.gen.css` より先に読み込むため、ここで読み込むとカスケードレイヤーの順序（`tokens.gen.css` の先頭の宣言）が変わる。
