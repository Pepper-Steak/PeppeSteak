# 画面ごとの仕様

状態: 設計たたき台

見た目の決まりは [UI の決まり](ui-guidelines.md) を見る。

- 「状態」の列の `設定名: 値` は、モックの各画面の設定（キャンバスの右のパネル）と同じ名前にした。実装では、それぞれを1つの画面状態として作り、受け入れ確認と画面テストの項目に使う。
- API は `api/openapi.yaml` の operationId で書く。「API なし」は、契約に対応する操作がまだ無いもの。
- 画面の一覧と表示の方針は [フロントエンド](frontend.md) を正本とする。ここはその詳細にあたる。
- 持ち主の候補は `getMe` の `borrowers` から取得し、借り手に紐づく API には選択中の `borrowerId` を渡す。

## 画面遷移

左のメニューの項目へは、どの画面からでも移れる。

### 入口

```mermaid
flowchart LR
  landing["紹介"] --> login["ログイン"]
  login -->|紹介ページへ| landing
  login -->|借り手| bHome["借り手のホーム"]
  login -->|貸し手| lHome["貸し手のホーム"]
  invite["招待の受け入れ"] -->|個人宛て| start["はじめに"]
  invite -->|組織宛て| vmList["VM の一覧"]
```

- 使用済みの招待リンクを開いた人は、ログイン画面へ案内する。
- API が 401 を返したときは、エラー画面を挟まずにログイン画面へ移す。ログインしたら、開いていた画面に戻す。
- 権限のない画面を開いたときは、エラー画面からホームへ戻す。存在しない対象を開いたときは、その対象の一覧（VM の詳細は VM の一覧、貸出の終了は借り手の一覧）へ、一覧が無い画面ではホームへ戻す。

### 借り手

```mermaid
flowchart TD
  start["はじめに"] -->|1. 鍵を登録| keys["接続の鍵"]
  keys -->|登録後: 次は VM を作成| create["VM の作成"]
  start -->|2. VM を作成| create
  home["ホーム"] --> vmList["VM の一覧"]
  home -->|次にやること| pubs["Web で公開"]
  home --> ops["操作履歴"]
  home --> detail["VM の詳細と接続案内"]
  vmList --> detail
  vmList --> create
  create -->|受け付け| detail
  create -.->|空きがない| createErr["VM の作成（空きがないとき）"]
  createErr -->|再試行| create
  create -.->|進み具合を見る| ops
  detail -->|接続できたら| pubs
  detail -->|VM の一覧へ戻る| vmList
```

- メニュー: ホーム、VM、Web で公開、接続の鍵、操作履歴、組織、利用案内。
- VM の作成を受け付けたあと、別の画面に移ってもよい。ホームに戻ったときに、完了か失敗を知らせる。

### 貸し手

```mermaid
flowchart LR
  lHome["ホーム"] -->|要対応をすべて見る| actions["要対応"]
  lHome -->|借り手を登録| register["借り手の登録"]
  lHome --> borrowers["借り手"]
  lHome --> hosts["提供ホスト"]
  actions --> history["処理履歴"]
  actions --> hosts
  actions --> borrowers
  actions --> orgs["組織"]
  register -->|招待リンクを発行| borrowers
  borrowers -->|貸出を終了| ending["貸出の終了"]
  ending -->|借り手の一覧へ戻る| borrowers
```

- メニュー: ホーム、借り手、組織、提供ホスト、処理履歴、利用案内。
- 期限と上限の変更、一時停止と再開は、借り手の画面で行を開いて行う。別の画面にはしない。

## 公開側

### 紹介

- 目的: 製品の紹介と、ログインへの入口。静的な内容だけを置く。
- 進む先: ログイン。
- API: なし。

### ログイン

- 目的: Google か GitHub でログインする（D-77）。
- 進む先: 借り手のホーム、貸し手のホーム、紹介（ログインする前に移動できる）。
- 状態: `state: normal` / `session`（ログインが切れて移ってきた）/ `unregistered`（登録のないアカウント）/ `excluded`（組織から除外されたアカウント、D-78）。理由と次にやることを出す。
  - `session` は、API の 401 で移ってきたときに出す。「ログインが切れました。ログインすると、開いていた画面に戻ります。」と伝える。ログインが切れる理由は無操作のほかにもある（D-57）ので、理由は限定しない。
- 紹介へのリンクは通常「紹介ページへ戻る」、`session` では「紹介ページを見る」とする。
- API: IdP のログインは OpenAPI の外。ログアウトは `logout`。

### 招待の受け入れ

- 目的: 招待リンクを開いた人が IdP でログインし、アカウントを紐付ける（D-58）。
- 進む先: 個人宛ては「はじめに」、組織宛ては VM の一覧。
- 状態: `state: personal` / `organization` / `expired` / `used`。リンクは一度だけ使え、72 時間で失効する。
- API: `acceptInvitation`。

### エラー画面

- 目的: 権限のない画面を開いたとき、存在しない対象を開いたときに、戻り先を示す。ログインが切れたとき（401）はこの画面を出さず、ログイン画面へ移す（「入口」）。
- 状態: `kind: forbidden`（403）/ `notfound`（404）、`contact: lender` / `orgAdmin` / `none`（403 の相談先）、`ownerSwitch: available` / `none`（持ち主を切り替えられるか）、`back: home` / `vmList` / `borrowers`（404 の戻り先）。
  - `forbidden` は、相談先を拒否の理由から決める。貸し手だけの操作（`auth.owner_required`）は貸し手、組織の管理者だけの操作（`organization.admin_required`）は組織の管理者。貸し手自身が見る場合や、相談しても解決しない拒否（`request.cross_origin` など）は相談先を出さない。
  - `notfound` の「持ち主」の切り替えの案内は、持ち主の候補が2つ以上あり、メニューで切り替えられる借り手の画面でだけ出す。
  - 戻る文字リンクには行き先の画面名を書く（「ホームへ」「VM の一覧へ」「借り手の一覧へ」）。
- API: 各 API の Problem 応答を受けて出す。

## 借り手

借り手の画面には、見出しの上に持ち主を出す（`owner: personal` / `org`）。メニューの持ち主の切り替えで変わり、選んだ持ち主は画面をまたいで覚える（モックでは画面ごとの切り替えまで）。

### ホーム

- 目的: 上限と使用量、期限、VM、処理中の操作、次にやることを一目で示す。
- 来る元: ログイン、メニュー。進む先: VM の詳細・一覧、Web で公開、操作履歴。
- 状態:
  - `stage: normal` / `soon`（7 日以内）/ `urgent`（1 日以内）: 期限の帯。延ばすときは貸し手に相談する案内を出す（延長の依頼は初期版では作らない）。
  - `lending: active` / `paused`: 一時停止中の帯（D-68）。
  - `next: publish` / `retry`: 「次にやること」のカード。
  - `done: none` / `created` / `published` / `failed`: 別の画面から戻ったときの完了の知らせ。
- API: `getMe`、`getBorrowerLending`、`listInstances`、`listOperations`。
- 未決: 期限の帯のしきい値（7 日・1 日）は仮。

### はじめに

- 目的: 初めての借り手に、鍵の登録 → VM の作成 → 公開の 3 ステップを示す。
- 来る元: 招待の受け入れ。
- 状態: `from: invite`（「招待を受け入れました」を出す）/ `login`。
- API: `getMe`、`listSSHKeys`、`listInstances`。

### VM の一覧

- 目的: 持ち主の VM をすべて並べる。メニューの「VM」の行き先。
- 進む先: VM の詳細、VM の作成。
- 状態: 一覧の4状態（通常・0件・読み込み中・失敗）を作る。
- API: `listInstances`、`getBorrowerLending`（台数の上限）。

### VM の作成

- 目的: 用途を選ぶだけで、テンプレートとサイズを決めて作る。
- 進む先: 受け付け後、VM の詳細と操作履歴。
- 状態:
  - 用途（Web サイトを公開・機械学習・Linux の勉強）ごとに、今の空きで作れるかを選ぶ前に出す。
  - 送信後は「作成中…」とし、二度押しを防ぐ。
  - `lending: paused`: 作成できない理由を帯で出す。
  - 空きがないとき（モックでは別の画面）: 失敗の帯、再試行、相談用にコピー、入力の保持。
- API: `listTemplates`、`listSizes`、`getBorrowerLending`（残りの上限）、`createInstance`（`Idempotency-Key` を付ける）。
- 未決: 用途とテンプレート・サイズの組み合わせ、所要時間の目安（1〜2 分）は仮。提供ホストの空きは借り手の API からは分からないため、事前の「作れます」表示は上限の残りだけで判断するか、API を足すかを決める。

### VM の詳細と接続案内

- 目的: 稼働状態、起動・停止・削除、接続案内、関連する公開を1か所にまとめる。
- 状態:
  - `conn: ready` / `preparing`（接続準備中）/ `host_key_unknown`（ホスト鍵不明）。
  - `fetch: ok` / `unknown`: 状態を取得できないときは「不明」と最終取得時刻。
  - `ssh: recent` / `never`: 最後の SSH 接続の時刻。
  - `lending: paused`: 起動・停止を押せない理由を帯で出す。
- 操作: 停止はすぐ依頼し、停止の Operation が `succeeded` になるまで進行状態を示す。停止の完了を確認したら10秒間「元に戻す」を出し、押したら新しい `Idempotency-Key` で起動を依頼する。停止するときは影響する公開を示す。削除は確認（消えるもの・残るもの）。
- API: `getInstance`、`getInstanceConnection`、`startInstance`、`stopInstance`、`getOperation`、`deleteInstance`、`listEndpoints`。鍵の照会のオン・オフ（D-81）は `updateInstance`。
- API なし: 最後の SSH 接続の時刻。
- 未決: ホスト鍵不明のときに接続してよいか（#32）。

### Web で公開

- 目的: 公開名・対象 VM・ポートの登録と解除、保留中の公開名の確認。
- 状態:
  - 登録の段階（名前の登録中 → 経路設定中 → 証明書の準備中 → 利用可能）。公開したばかりの名前は最大 5 分つながらないことがあると添える（D-84）。
  - 一覧の4状態。
  - `lending: paused`。
- 操作: 解除はすぐ依頼し、解除の完了と公開名が保留中であることを確認して「元に戻す」を出す。押したら同じ名前・対象 VM・ポートで登録し直す。ポートは番号を入力する。
- API: `listEndpoints`、`createEndpoint`、`getEndpoint`、`deleteEndpoint`、`getOperation`、`listPublicNames`。

### 接続の鍵

- 目的: Ed25519 公開鍵の登録・削除と、fingerprint の表示。
- 操作: 貼り付けか、`.pub` ファイルの選択。鍵の作り方を OS ごとに折りたたんで示す。登録ボタンは押せるままにし、不備があれば理由を出して入力欄に戻す。登録後に「次は VM を作成」を出す。
- API: `listSSHKeys`、`registerSSHKey`、`deleteSSHKey`。

### 操作履歴

- 目的: 依頼者、対象、段階、失敗箇所、再試行。
- 状態: 一覧の4状態。進行中の行には所要時間の目安。失敗の行には再試行と相談用にコピー。
- API: `listOperations`、`getOperation`、`retryOperation`。

### 組織

- 目的: 招待制の組織の申請と取り下げ、メンバーの管理（D-79、D-82）。
- 状態:
  - `org: active` / `none`（未申請。申請フォーム）/ `pending`（承認待ち）。
  - `role: admin` / `member`: メンバーには招待・変更の操作を出さず、管理者を案内する。
  - `draft: none` / `leaving` / `restored`: 申請の下書き。
- 操作: 招待リンクの発行、GitHub のユーザー名での追加、外す、除外（名前を入力して確定）、管理者の指名。
- API: `listOrganizations`、`getOrganization`、`applyOrganization`、`withdrawOrganizationApplication`。メンバー管理は `listOrganizationMembers`、`createOrganizationInvitation`、`lookupGitHubUser`、`addOrganizationMember`、`updateOrganizationMember`、`removeOrganizationMember`。

### 利用案内

- 目的: 状態の見方、期限のルール、元に戻せる操作、確認の出し方、記録していることと保存期間（D-67、D-75）、管理用の VM の夜間の再起動（D-86）、公開名どうしの cookie（D-17）、用語、F-14 の料金案内（ユーモア要素で、実際の料金を示すものではない）。
- API: なし。

## 貸し手

### ホーム

- 目的: 全体が正常かと、要対応の上位を示し、各画面へ案内する。操作は並べない。
- 状態: 要対応の件数と、重要な順の上位 3 件。借り手の期限、提供ホストの容量。
- API: `adminListActionRequired`、`adminListLendings`、`adminListComputeHosts`、借り手の表示名取得に `adminListUsers` と `adminListOrganizations`。

### 要対応

- 目的: 自動で直らない問題を、重要な順に並べる（D-50 ほか）。直ると消える。
- API: `adminListActionRequired`。
- 未決: 異常・注意の分け方と並び順は仮。

### 借り手

- 目的: 借り手ごとの状態、期限、使用量、VM の一覧と編集。
- 操作:
  - 行を押して、期限と上限を変更する。保存はすぐ実行して「元に戻す」。
  - 一時停止・再開（D-68）。
  - 貸出の終了へ進む。
  - 残ったディスクの削除（確認あり）。
  - 発行した招待リンクの確認と取り消し。
- 状態: `list`（一覧の4状態）。
- API: `adminListLendings`、`adminGetLending`、`adminListUsers`、`adminListOrganizations`、`listSizes`、`adminUpdateLending`、`adminPauseLending`、`adminResumeLending`、`adminListLendingInstances`、`adminDeleteInstance`、`getOperation`。
- API なし: 招待リンクの一覧と取り消し。
- 未決: 期限の延長の決まり（#26）。残ったディスクを誰が消すかと保持期間（#26）。

### 借り手の登録

- 目的: 借り手を登録して招待リンクを発行し、上限と期限を決めて貸し出す。
- 操作: 使いみちのひな型（授業の課題用・研究用・自分で決める）を選ぶと、期限と上限が入る。メールアドレスは聞かず、誰に渡すかのメモを書く。登録後にリンクとコピーボタン、失効の日時（72 時間）を出す。
- 状態: `draft: none` / `leaving` / `restored`。
- API: `adminCreateUserInvitation` で利用者を登録してリンクを受け取り、続けて返された `user.id` を使って `adminCreateLending` を呼ぶ。最初の送信は1つの操作に見せる。
- 貸出を作れなかった場合は、招待が発行済みであることと失敗理由を示す。同じ画面では借り手 ID・招待情報・入力を保持し、期限や上限を直して貸出作成だけを再試行できる。貸出作成の応答が確認できなかった場合は、`adminListLendings` でその借り手の貸出を確認してから再試行する。
- 画面を離れた後は、`adminListUsers` と `adminListLendings` から登録済みの個人の借り手と貸出の有無を確認し、対象を選んで貸出作成から再開する。招待発行の応答が確認できなかった場合も、利用者の一覧を確認してから次の操作を選ぶ。
- 招待トークンは表示中の画面のメモリに保持する。リンクを失い、外部 ID がまだ紐付いていない利用者には、対象を確認して `adminCreateUserInvitationForExistingUser` で新しいリンクを発行する。以前のリンクは失効または使用済みになるまで有効な場合があることを示す。
- 未決: ひな型の中身は仮。

### 提供ホスト

- 目的: ホストごとの容量と使用量、テンプレートの管理。
- 操作: 貸出容量の変更と保守中の切り替え。テンプレートの登録と有効・無効の切り替え。サイズは決まった種類で、画面からは変えない。
- 状態: `list`（一覧の4状態）。
- API: `adminListComputeHosts`、`adminUpdateComputeHost`、`adminListTemplates`、`adminRegisterTemplate`、`adminUpdateTemplate`。

### 貸出の終了

- 目的: 失われる接続と公開、終了処理の進み具合、残るディスクを示す。
- 操作: 借り手の名前を入力して確定する。
- 状態: `view: confirm` / `running`（公開停止 → VM 停止 → 冷却 の進み具合）。
- API: `adminGetLending`、`adminListUsers` または `adminListOrganizations`、`adminListLendingInstances`、`adminListLendingEndpoints`、`adminTerminateLending`、`getOperation`。

### 処理履歴

- 目的: 貸し手から見た全体の処理の記録。
- 状態: `list`（一覧の4状態）。日時に相対時間を添える。
- API: `adminListOperations`、`adminListUsers`、`adminListOrganizations`、`adminListLendings`、`adminListLendingInstances`、`adminListLendingEndpoints`、`getOperation`、`retryOperation`。

### 組織（貸し手）

- 目的: 組織の申請の承認と却下、組織の一覧、GitHub の Org 連携（D-79、D-80）。
- 操作: 承認と貸出の作成を順に送る。貸出の作成が失敗したら、承認済みで貸出のない組織として表示し、貸出を付け直せるようにする。招待制から GitHub の Org 連携に切り替える前に、外れる人を確認する。
- API: `adminListOrganizations`、`adminApproveOrganization`、`adminCreateLending`、`adminRejectOrganization`、`adminUpdateOrganization`。GitHub の Org 連携は `adminListGitHubInstallations`、`adminCreateGitHubOrganization`、`adminPreviewGitHubConversion`、`adminConvertOrganizationToGitHub`。

### 利用案内（貸し手）

- 目的: 状態の見方、期限と貸出の終了、元に戻せる操作、確認の出し方、用語。
- API: なし。
