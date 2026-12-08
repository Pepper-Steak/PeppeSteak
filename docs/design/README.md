# 画面の見本（モックとデザインシステム）

デザイン担当が claude.ai で作った「PeppeSteak 管理画面モック」と「PeppeSteak デザインシステム」の写し。

- 写しの版: モックは版 1796261322。デザインシステムは、`system/tokens.json`・`system/tokens.css`・`system/README.md` が版 1795402225、部品の見本（`system/components/`）が版 1795140703。
- モックの正本は claude.ai 側。写しを直接直さず、正本を直してから写し直す（「更新のしかた」）。
- **値（色・文字・余白）の正本はリポジトリの `frontend/src/presentation/ui/tokens/tokens.json`**、部品の実装は `frontend/src/presentation/ui/`。デザインシステムと `system/` の写しは見本として使い、値はここから写さない。モックの中の入力欄の枠線と、注意・停止の丸の色は、トークンより薄い。
- 仕様とモックが食い違うときは、仕様（`screens.md`・`ui-guidelines.md`）を優先し、食い違いを Issue で知らせる。

## モックのファイルの読み方

`mock/*.dc.html` はデザインツール専用の書き方で、ブラウザでそのまま開いても正しく表示されない。`<script type="text/x-dc">` の `data-props` がその画面の**状態の設定**で、`screens.md` の `設定名: 値` と同じ名前にしてある。状態ごとに何が変わるかは `renderVals()` で分かる。

## 写してはいけないもの

- **インラインの `style` の値。** モックは値を直接書いている。`system/components/bundle.css` のクラス名（`ps-btn` など）は実装のクラス名と同じではない。
- **モックの中だけの動き。** 検索・並べ替え・招待リンクの取り消しなど、見た目だけの部品がある。一覧は [`mock/MockGuide.dc.html`](mock/MockGuide.dc.html) の「見た目だけの部品」。
- **API が無い機能。** `screens.md` で「API なし」と書いたものは、契約ができるまで画面に出さない。
- **未決の値。** `ui-guidelines.md` の「まだ決まっていないこと」と `screens.md` の「未決」にある値は仮。定数にまとめ、Issue の番号を添える。

`ErrorStates.dc.html` と `MockGuide.dc.html` は仕様に合わせて写しを修正済み。claude.ai の原本への反映と写し直しは #184 で追う。

## 画面とファイルの対応

### 公開側

| 画面 | モック | screens.md の節 | 状態の設定（最初の値がふだん） |
| --- | --- | --- | --- |
| 紹介ページ | [`mock/Landing.dc.html`](mock/Landing.dc.html) | 公開側 › 紹介 | — |
| ログイン | [`mock/Login.dc.html`](mock/Login.dc.html) | 公開側 › ログイン | `state`: normal / session / unregistered / excluded |
| 招待の受け入れ | [`mock/Invite.dc.html`](mock/Invite.dc.html) | 公開側 › 招待の受け入れ | `state`: personal / organization / expired / used |
| エラー画面（権限なし・見つからない） | [`mock/ErrorStates.dc.html`](mock/ErrorStates.dc.html) | 公開側 › エラー画面 | `kind`: forbidden / notfound<br>`contact`: lender / orgAdmin / none<br>`ownerSwitch`: available / none<br>`back`: vmList / home / borrowers |

### 借り手

| 画面 | モック | screens.md の節 | 状態の設定（最初の値がふだん） |
| --- | --- | --- | --- |
| 借り手のホーム | [`mock/Main.dc.html`](mock/Main.dc.html) | 借り手 › ホーム | `done`: none / created / published / failed<br>`owner`: personal / org<br>`lending`: active / paused<br>`next`: publish / retry<br>`stage`: normal / soon / urgent |
| 借り手のホーム（はじめて） | [`mock/Start.dc.html`](mock/Start.dc.html) | 借り手 › はじめに | `from`: invite / login<br>`owner`: personal / org |
| VM の一覧 | [`mock/VmList.dc.html`](mock/VmList.dc.html) | 借り手 › VM の一覧 | `owner`: personal / org |
| VM の作成 | [`mock/VmCreate.dc.html`](mock/VmCreate.dc.html) | 借り手 › VM の作成 | `lending`: active / paused<br>`owner`: personal / org |
| VM の作成（空きがないとき） | [`mock/VmCreateError.dc.html`](mock/VmCreateError.dc.html) | 借り手 › VM の作成 | `lending`: active / paused<br>`owner`: personal / org |
| VM の詳細と接続案内 | [`mock/VmDetail.dc.html`](mock/VmDetail.dc.html) | 借り手 › VM の詳細と接続案内 | `ssh`: recent / never<br>`lending`: active / paused<br>`owner`: personal / org<br>`conn`: ready / preparing / host_key_unknown<br>`fetch`: ok / unknown |
| Web で公開（公開サービス） | [`mock/Publications.dc.html`](mock/Publications.dc.html) | 借り手 › Web で公開 | `lending`: active / paused<br>`owner`: personal / org<br>`list`: normal / empty / loading / error |
| 接続の鍵（SSH 公開鍵） | [`mock/SshKeys.dc.html`](mock/SshKeys.dc.html) | 借り手 › 接続の鍵 | — |
| 操作履歴 | [`mock/Operations.dc.html`](mock/Operations.dc.html) | 借り手 › 操作履歴 | `owner`: personal / org<br>`list`: normal / empty / loading / error |
| 組織 | [`mock/Org.dc.html`](mock/Org.dc.html) | 借り手 › 組織 | `draft`: none / leaving / restored<br>`role`: admin / member<br>`org`: active / none / pending |
| 利用案内 | [`mock/Guide.dc.html`](mock/Guide.dc.html) | 借り手 › 利用案内 | — |

### 貸し手

| 画面 | モック | screens.md の節 | 状態の設定（最初の値がふだん） |
| --- | --- | --- | --- |
| 貸し手のホーム | [`mock/LenderAdmin.dc.html`](mock/LenderAdmin.dc.html) | 貸し手 › ホーム | — |
| 要対応 | [`mock/LenderActions.dc.html`](mock/LenderActions.dc.html) | 貸し手 › 要対応 | — |
| 借り手の一覧 | [`mock/LenderBorrowers.dc.html`](mock/LenderBorrowers.dc.html) | 貸し手 › 借り手 | `list`: normal / empty / loading / error |
| 借り手の登録 | [`mock/LenderRegister.dc.html`](mock/LenderRegister.dc.html) | 貸し手 › 借り手の登録 | `draft`: none / leaving / restored |
| 提供ホスト | [`mock/LenderHosts.dc.html`](mock/LenderHosts.dc.html) | 貸し手 › 提供ホスト | `list`: normal / empty / loading / error |
| 貸出の終了 | [`mock/LendingEnd.dc.html`](mock/LendingEnd.dc.html) | 貸し手 › 貸出の終了 | `view`: confirm / running |
| 貸し手の処理履歴 | [`mock/LenderHistory.dc.html`](mock/LenderHistory.dc.html) | 貸し手 › 処理履歴 | `list`: normal / empty / loading / error |
| 組織（貸し手） | [`mock/LenderOrgs.dc.html`](mock/LenderOrgs.dc.html) | 貸し手 › 組織（貸し手） | — |
| 貸し手の利用案内 | [`mock/LenderGuide.dc.html`](mock/LenderGuide.dc.html) | 貸し手 › 利用案内（貸し手） | — |

## 更新のしかた

1. claude.ai でモックかデザインシステムを直す。
2. 値を変えたときは、先に `tokens.json` を直して `pnpm run generate:tokens` を実行し、部品を直す。
3. このフォルダーを写し直す。`mock/` には `project/` 以下の `.dc.html` と `canvas.json`（カラー案を除く）を、`system/` にはデザインシステムの `project/` 以下（`design-system.json` を除く）を置く。
4. この README の写しの版を更新する。
5. 仕様が変わったなら、`screens.md` と `ui-guidelines.md` も同じ PR で直す。
