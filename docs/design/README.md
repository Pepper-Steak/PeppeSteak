# 画面の見本（モックとデザインシステム）

デザイン担当が claude.ai で作った「PeppeSteak 管理画面モック」と「PeppeSteak デザインシステム」の写し。実装する人と AI が、リポジトリの中だけで画面の見本を参照できるように置く。

- 写した日: 2026-11-20（モックは版 1795163018、デザインシステムは版 1795140703）
  - 2026-11-24: デザインシステムの `system/tokens.json`・`system/tokens.css`・`system/README.md` を版 1795402225 に写し直した（コントラスト不足の3色を濃くし、余白と大きさのトークンを追加）。部品の見本（`system/components/`）とモックは 2026-11-20 のまま。
- モックの正本は claude.ai 側。写しを直接直さず、正本を直してから写し直す（「更新のしかた」）。
- **値（色・文字・余白）の正本はリポジトリの `frontend/src/presentation/ui/tokens/tokens.json`**、部品の実装は `frontend/src/presentation/ui/`（2026-11-23 から）。デザインシステムと `system/` の写しは見本として使い、値はここから写さない。モックの中の色は古い値のまま（入力欄の枠線・注意と停止の丸を濃くする前）。
- カラー案のボード（`Color01`〜`Color10`）は過去の案なので写していない。

## 何をどの順に読むか

画面を実装するときは、次の順に読む。

1. [画面ごとの仕様](../architecture/screens.md) — 画面の目的、行き来、状態、使う API。**仕様の正本**。
2. [UI の決まり](../architecture/ui-guidelines.md) — ボタン、確認の3段階、状態の表し方、言葉、日時など。
3. [共通部品とトークン](../../frontend/src/presentation/ui/README.md) — 画面を組む部品と、色・文字・余白のトークン。開発サーバーの `/console/_ui` で全部品の状態を見られる。デザインシステムの考え方は [`system/README.md`](system/README.md) と `system/components/<部品>/README.md`。
4. `mock/<画面>.dc.html` — その画面の見本。配置と文言と状態の出し方を確かめるために使う。
5. [フロントエンドの実装の方針](../architecture/frontend.md#実装の方針) と [ADR](../adr/2026-11-20-frontend-react-vite.md) — React・Vite での作り方。

仕様とモックが食い違うときは、仕様（`screens.md`・`ui-guidelines.md`）を優先し、食い違いを Issue で知らせる。

## モックのファイルの読み方

`mock/*.dc.html` はデザインツール専用の書き方で、ブラウザでそのまま開いても正しく表示されない。中身は次のように読む。

| 書き方                                      | 意味                                                              |
| ------------------------------------------- | ----------------------------------------------------------------- |
| `<x-dc>` の中の HTML                        | 画面の見た目。配置、文言、部品の並び                              |
| `<sc-if value="{{x}}">…</sc-if>`            | `x` が真のときだけ表示する                                        |
| `<sc-for list="{{xs}}" as="x">…</sc-for>`   | `xs` の要素ごとに繰り返す                                         |
| `{{name}}`                                  | 下のスクリプトの `renderVals()` が返す値を差し込む                |
| `<script type="text/x-dc">` の `data-props` | その画面の**状態の設定**。`screens.md` の `設定名: 値` と同じ名前 |
| `renderVals()`                              | 状態ごとに表示を変える計算。各状態で何が変わるかが分かる          |
| `onClick="{{fn}}"`                          | 押したときの動き（モックの中だけの仮の動き）                      |

## 写してはいけないもの

- **インラインの `style` の値。** モックは値を直接書いている。実装では共通部品（`presentation/ui/`）と役割のトークン（`var(--accent)` など）で組む。`system/components/bundle.css` のクラス名（`ps-btn` など）は実装のクラス名と同じではない。
- **仮のデータ。** `yamada`、`dev-box`、`2026-10-19 14:02` などの名前・日時・数値は例。実際の値は API から取る。
- **モックの中だけの動き。** 検索・並べ替え・招待リンクの取り消しなど、見た目だけの部品がある。一覧は [`mock/MockGuide.dc.html`](mock/MockGuide.dc.html) の「見た目だけの部品」。
- **API が無い機能。** 最後の SSH 接続、招待リンクの一覧と取り消し。`screens.md` で「API なし」と書いたものは、契約ができるまで画面に出さない。
- **未決の値。** `ui-guidelines.md` の「まだ決まっていないこと」にある値（10 秒、1〜2 分、7 日・1 日のしきい値など）は仮。定数にまとめ、Issue の番号を添える。

## 画面とファイルの対応

### 公開側

| 画面                                               | モック                                                 | screens.md の節         | 状態の設定（最初の値がふだん）                    |
| -------------------------------------------------- | ------------------------------------------------------ | ----------------------- | ------------------------------------------------- |
| 紹介ページ                                         | [`mock/Landing.dc.html`](mock/Landing.dc.html)         | 公開側 › 紹介           | —                                                 |
| ログイン                                           | [`mock/Login.dc.html`](mock/Login.dc.html)             | 公開側 › ログイン       | `state`: normal / unregistered / excluded         |
| 招待の受け入れ                                     | [`mock/Invite.dc.html`](mock/Invite.dc.html)           | 公開側 › 招待の受け入れ | `state`: personal / organization / expired / used |
| エラー画面（ログイン切れ・権限なし・見つからない） | [`mock/ErrorStates.dc.html`](mock/ErrorStates.dc.html) | 公開側 › エラー画面     | `kind`: session / forbidden / notfound            |

### 借り手

| 画面                        | モック                                                     | screens.md の節              | 状態の設定（最初の値がふだん）                                                                                                                                     |
| --------------------------- | ---------------------------------------------------------- | ---------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| 借り手のホーム              | [`mock/Main.dc.html`](mock/Main.dc.html)                   | 借り手 › ホーム              | `done`: none / created / published / failed<br>`owner`: personal / org<br>`lending`: active / paused<br>`next`: publish / retry<br>`stage`: normal / soon / urgent |
| 借り手のホーム（はじめて）  | [`mock/Start.dc.html`](mock/Start.dc.html)                 | 借り手 › はじめに            | `from`: invite / login<br>`owner`: personal / org                                                                                                                  |
| VM の一覧                   | [`mock/VmList.dc.html`](mock/VmList.dc.html)               | 借り手 › VM の一覧           | `owner`: personal / org                                                                                                                                            |
| VM の作成                   | [`mock/VmCreate.dc.html`](mock/VmCreate.dc.html)           | 借り手 › VM の作成           | `lending`: active / paused<br>`owner`: personal / org                                                                                                              |
| VM の作成（空きがないとき） | [`mock/VmCreateError.dc.html`](mock/VmCreateError.dc.html) | 借り手 › VM の作成           | `lending`: active / paused<br>`owner`: personal / org                                                                                                              |
| VM の詳細と接続案内         | [`mock/VmDetail.dc.html`](mock/VmDetail.dc.html)           | 借り手 › VM の詳細と接続案内 | `ssh`: recent / never<br>`lending`: active / paused<br>`owner`: personal / org<br>`conn`: ready / preparing / host_key_unknown<br>`fetch`: ok / unknown            |
| Web で公開（公開サービス）  | [`mock/Publications.dc.html`](mock/Publications.dc.html)   | 借り手 › Web で公開          | `lending`: active / paused<br>`owner`: personal / org<br>`list`: normal / empty / loading / error                                                                  |
| 接続の鍵（SSH 公開鍵）      | [`mock/SshKeys.dc.html`](mock/SshKeys.dc.html)             | 借り手 › 接続の鍵            | —                                                                                                                                                                  |
| 操作履歴                    | [`mock/Operations.dc.html`](mock/Operations.dc.html)       | 借り手 › 操作履歴            | `owner`: personal / org<br>`list`: normal / empty / loading / error                                                                                                |
| 組織                        | [`mock/Org.dc.html`](mock/Org.dc.html)                     | 借り手 › 組織                | `draft`: none / leaving / restored<br>`role`: admin / member<br>`org`: active / none / pending                                                                     |
| 利用案内                    | [`mock/Guide.dc.html`](mock/Guide.dc.html)                 | 借り手 › 利用案内            | —                                                                                                                                                                  |

### 貸し手

| 画面             | モック                                                         | screens.md の節             | 状態の設定（最初の値がふだん）           |
| ---------------- | -------------------------------------------------------------- | --------------------------- | ---------------------------------------- |
| 貸し手のホーム   | [`mock/LenderAdmin.dc.html`](mock/LenderAdmin.dc.html)         | 貸し手 › ホーム             | —                                        |
| 要対応           | [`mock/LenderActions.dc.html`](mock/LenderActions.dc.html)     | 貸し手 › 要対応             | —                                        |
| 借り手の一覧     | [`mock/LenderBorrowers.dc.html`](mock/LenderBorrowers.dc.html) | 貸し手 › 借り手             | `list`: normal / empty / loading / error |
| 借り手の登録     | [`mock/LenderRegister.dc.html`](mock/LenderRegister.dc.html)   | 貸し手 › 借り手の登録       | `draft`: none / leaving / restored       |
| 提供ホスト       | [`mock/LenderHosts.dc.html`](mock/LenderHosts.dc.html)         | 貸し手 › 提供ホスト         | `list`: normal / empty / loading / error |
| 貸出の終了       | [`mock/LendingEnd.dc.html`](mock/LendingEnd.dc.html)           | 貸し手 › 貸出の終了         | `view`: confirm / running                |
| 貸し手の処理履歴 | [`mock/LenderHistory.dc.html`](mock/LenderHistory.dc.html)     | 貸し手 › 処理履歴           | `list`: normal / empty / loading / error |
| 組織（貸し手）   | [`mock/LenderOrgs.dc.html`](mock/LenderOrgs.dc.html)           | 貸し手 › 組織（貸し手）     | —                                        |
| 貸し手の利用案内 | [`mock/LenderGuide.dc.html`](mock/LenderGuide.dc.html)         | 貸し手 › 利用案内（貸し手） | —                                        |

## 更新のしかた

1. claude.ai でモックかデザインシステムを直す。
2. 値を変えたときは、先に `tokens.json` を直して `pnpm run generate:tokens` を実行し、部品を直す。
3. このフォルダーを写し直す。`mock/` には `project/` 以下の `.dc.html` と `canvas.json`（カラー案を除く）を、`system/` にはデザインシステムの `project/` 以下（`design-system.json` を除く）を置く。
4. この README の「写した日」と版、画面とファイルの対応を更新する。
5. 仕様が変わったなら、`screens.md` と `ui-guidelines.md` も同じ PR で直す。
