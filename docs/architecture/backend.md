# バックエンド

状態: 設計たたき台

API、Worker、照会専用入口、VM 向けの受付口、外部製品との連携を扱う。
処理の流れは [アーキテクチャ](architecture.md#処理の流れ) を正本とする。

## 実行単位

初期は1つの Go のプロセスで、次の4つを動かす。

- API（管理 UI 向け）
- Worker（Proxmox・Caddy・Route 53 への反映、期限の検出、再照合、GitHub の Org の同期）
- 照会専用入口（踏み台向け）
- VM 向けの受付口（借り手の VM からのホスト鍵の受け取りと、鍵の照会）

照会専用入口と VM 向けの受付口は、管理 UI 向けの API とは別の listener で待ち受ける。そうすることで、踏み台や借り手の VM から他の API へ届かないようにする。
依存の組み立ては `cmd/PeppeSteak` で行う。HTTP ルーティングは標準の `net/http` と oapi-codegen の生成コード（D-90）。既存の本文必須/null 検査は `api/openapi.yaml` から生成して埋め込んだ定義を kin-openapi で照合する（[API の入力規則](api.md#api-の責任)）。
UI のビルド結果とマイグレーションの SQL はバイナリに埋め込み、管理 UI も同じプロセスから配る（D-52。実装は `internal/presentation/console`）。配置と更新は [インフラ構成](infrastructure.md#管理-vm-の配置と更新)。

## ログインと認可

- 管理 UI のログインは外部 IdP に任せる（D-09）。初期版の IdP は Google（OIDC）と GitHub（GitHub App、OAuth 2.0）とする（D-77）。パスワード・メール認証・passkey は実装しない。
- 利用者は、外部 ID（発行元と主体の組。OIDC では `iss` と `sub`）を User に紐付けて識別する。紐付けのない外部 ID は、組織への招待なしの参加（D-78、D-80）を除いてログインさせない。メールアドレスは保存しない（D-58）。
- 認可は、画面で操作を隠すだけで済ませず、対象 ID を受け取る API ごとに検証する。
  - 他の借り手の VM・Endpoint・Operation は、一覧・詳細・変更のいずれでも返さない。
  - 組織の VM・Endpoint・Operation は、所属の有効なメンバーだけに返す。所属は要求のたびに確かめる。
  - [OWASP のオブジェクト単位の認可](https://owasp.org/API-Security/editions/2023/en/0xa1-broken-object-level-authorization/)。
- VM と公開の操作は、操作する人が個人の貸出の本人か組織の所属の有効なメンバーで、その貸出が有効で期限内のときだけ受け付ける。

### 外部の認証

認証の手段は差し替え・追加できる形にする（D-59）。

| 層 | 責任 |
| --- | --- |
| domain（identity） | 外部 ID（発行元と主体の Value Object）、User と外部 ID の紐付け、招待、組織と外部のグループ（Workspace のドメイン・GitHub の Org）の対応、所属の経路ごとの有効性。OIDC・GitHub を知らない |
| application（identity） | 「外部の認証」の port（ログインの開始と、戻ってきた結果から確かめた外部 ID・表示名・外部のグループを返す）と、「外部のグループの所属」の port（GitHub の Org のメンバーを読む）。招待の受け入れ、組織への参加、ログイン、ログアウト、組織の申請・承認・同期のユースケース |
| infrastructure | IdP ごとの adapter。共通して、Authorization Code フローと PKCE、`state`、クライアントの認証（可能なら `private_key_jwt`）を扱い、利用者のトークンは保存しない。Google は OIDC で `nonce`・`iss` と ID Token を検証し、`iss` を `https://accounts.google.com` に揃え、`hd` を外部のグループとして返す。GitHub は `GET /user` の `id` を主体にし、App の installation token で Org のメンバーを読む（D-77、D-78、D-80） |
| presentation | IdP ごとのログインとコールバックの URL。IdP ごとに別のコールバック URL を使う |
- IdP は起動設定で追加する。別の認証手段を足すときは、同じ port を実装する adapter を足す。
- IdP ごとの起動設定は、クライアント ID とコールバック URL。GitHub は App の ID も持つ。クライアントシークレットと GitHub App の秘密鍵は秘密情報として別に渡す。
- Google の adapter は、要求の `hd` を画面の補助として付けるだけで、判定には ID Token の `hd` を使う（D-78）。
- 招待・ログイン・セッション・認可は、認証の手段の種類（OIDC か OAuth 2.0 か）に依存させない。IdP ごとの違いは、adapter と外部のグループの確かめ方だけで扱う（D-59）。
- [OWASP の OAuth2 Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/OAuth2_Cheat_Sheet.html)。

### 招待

- 貸し手は個人の借り手へ、貸し手と組織の管理者は招待制の組織へ、画面で招待リンクを発行し、自分の連絡手段で渡す。製品はメールを送らない（D-58、D-82）。
- 受け取った人がリンクを開いて IdP でログインすると、その外部 ID を招待先の User に紐付け、組織への招待ならその組織に加える。既存の User への招待なら、外部 ID を追加する。
- GitHub のアカウントはユーザー名でも招待できる。`GET /users/{username}` で数値の `id` に1回だけ変換し、表示名とアバターを見せて確かめてから、外部 ID として登録する。
- リンクのトークンは乱数とし、一度だけ使え、72時間で失効する。DB にはハッシュだけを保存する。
- 紐付けたときの IdP の表示名を記録し、貸し手が一覧で確かめて紐付けを解除できる。
- 最初の貸し手は、管理 VM の上で同じバイナリのコマンドを実行して招待リンクを発行する。

### セッションと CSRF

管理 UI（`iaas.tukushityann.net`）と借り手のアプリ（`*.iaas.tukushityann.net`）は、ブラウザから見て同一サイトになる。
SameSite cookie だけでは、借り手のアプリからの CSRF と cookie の上書きを防げないので、次を必須とする（D-17）。

- セッション cookie は名前に `__Host-` を付け、`Secure`・`HttpOnly`・`SameSite=Lax`・`Path=/` とし、`Domain` を指定しない。
- 状態を変える要求では、`Origin` が `https://iaas.tukushityann.net` と完全一致すること、`Sec-Fetch-Site` が `same-origin` であることを検査する。`same-site` は拒否する。
- `__Host-` の付かない同名の cookie は読まない。
- 紹介ページは静的な内容だけにし、借り手が書いた内容を同じオリジンに載せない。
- 借り手のアプリが大量の cookie を仕込むと、管理 UI へのリクエストのヘッダーが大きくなりすぎて開けなくなりうる。既知の制約とする。

[OWASP の CSRF 対策](https://cheatsheetseries.owasp.org/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.html)。

セッションの状態は管理 DB に置く（D-57）。

- cookie には、CSPRNG で作った識別子と、160 ビット以上の検証子だけを入れる。署名鍵は持たない。
- DB には識別子と検証子の SHA-256 だけを保存し、定数時間で比べる。
- ログインのたびに新しいセッションを作る。
- 無操作30分とログインから8時間で、サーバー側で失効させる。画面の自動の polling では無操作の時間を延ばさない。
- ログアウト・利用者の登録解除・外部 ID の紐付けの解除で、DB からセッションを消す。貸出の終了や組織から外れたときは、要求ごとの認可でその貸出の操作を拒否する。
- セッションを含む応答は `Cache-Control: no-store` にする。ログには識別子だけを出す。

[OWASP のセッション管理](https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html)。

## 組織

借り手としての組織を扱う（D-79〜D-82）。

- 招待制の組織は、組織を作れる利用者の申請を、貸し手が承認して作る。承認では、Google のアカウントの扱い（「招待した人だけ」か「Workspace 全体」とそのドメイン）、「Workspace 全体」から入った人が組織を作れるかを決める（D-78）。
- 承認は組織の状態と設定だけを変える。貸出は、貸し手が個人の貸出を作るときと同じ lending の操作で付け、上限と期限はそこで決める。lending は、借り手が承認済みの組織かを identity の契約で確かめてから貸出を作るので、承認の前の組織には貸出が付かない（[ADR](../adr/2026-11-20-organization-api.md)）。
- 申請は1人1つまで。承認の前なら取り下げられ、30日を過ぎたら Worker が取り下げにする。却下・取り下げの後は組織として残さず、監査の記録に残す。
- GitHub の Org 連携の組織は、貸し手が App のインストール先の一覧から Org を選んで作る（D-80）。招待制の組織から変えるときは、外れる人を貸し手に見せてから確定する。
- 組織を作れるか、組織の管理者になれるかは、その時点の立場で判断する（D-79、D-82）。

所属の経路と、所属が有効な間は次のとおり。

| 経路 | 加わり方 | 有効な間 |
| --- | --- | --- |
| 招待 | 招待リンク、GitHub のユーザー名（D-58） | 外されるまで |
| GitHub の Org | 同期で active なメンバーと確かめる（D-80） | 確かめてから24時間 |
| Workspace のドメイン | ID Token の `hd` が一致するアカウントでログインする（D-78） | 最後のログインから7日 |
- 所属は、保存した経路と確かめた時刻から、API の要求・踏み台の照会・VM の鍵の照会のたびに判定する。失効を書き込む処理は要らない。
- 紐付けのない外部 ID でログインしたときは、次の順に確かめる。どれにも当たらなければ、登録のないアカウントとして拒否する。
  - GitHub: 有効な貸出を持つ組織が連携した Org をその場で同期し、active なメンバーなら User を作って組織に加える。
  - Google: `hd` が「Workspace 全体」の組織のドメインと一致し、除外されていなければ、User を作って組織に加える。

GitHub の Org の同期は、Worker が10分ごとに行う（D-80）。

1. App の秘密鍵で JWT を作り、インストール先の一覧（Org の数値の ID と今の名前）を取る。
2. 有効な貸出を持つ組織が連携している Org ごとに installation token を作り、`GET /orgs/{org}/members` をページごとに読む。
3. メンバーの数値の `id` と組織の所属を照らし、確かめた時刻を更新し、出入りを監査の記録に残す。

- 有効な貸出のない組織は同期しない。貸出を付けたら、すぐにその組織の Org を同期する。
- 失敗したら要対応に出す。インストール先の一覧から消えたときは、連携が切れたことを示す。App が入れ直されたら、Org の ID で同じ組織につなぎ直す。
- installation token は保存しない。

## API の責任

- 上限・容量・公開名（形式・予約名・重複）・対象ポートを検証する。
- 他コンテキストが貸出状態の意味や作業受付可否を判定するときは、`application/lending` が公開する `IsTerminatedStatus`・`CanAcceptWork` を使う。
- VM の作成・起動・停止・削除、公開・解除、貸出終了の依頼を Operation として保存し、ID を返す。
- 依頼キーで再送を識別し、同じ依頼を二重に実行しない。
- 一覧・詳細では、希望する状態と、観測した状態・取得時刻を分けて返す。
- 貸し手には要対応の一覧を返す（対象は D-50）。
  - 保存された停止中の Operation と各コンテキストの最新の観測を読み出し、要対応を照会時点で判定する。検出・観測時刻を返し、Operation の対象 ID は共通の詳細 API で使う ID とする。
  - 秘密情報の取得契約には表示用 ID と期限・入れ替え日のメタデータだけを含める。Worker の停止は最後の実行時刻と運用側が定めた判定間隔から判断する。判定間隔の既定値や優先度の並びはここでは定めない。
- 貸し手に提供ホストの容量・割当済み・状態を返し、貸出容量と保守中を同期で変更する（`GET`・`PATCH /admin/compute-hosts`、D-49、D-89）。`domain/lending` の `ComputeHost` 集約が容量の不変条件を守り、割当済みと予約の合計を1項目でも下回る容量は 409 `compute_host.capacity_below_allocated` にする。状態は、保守中なら `maintenance`、そうでなければ Worker の最後の観測から決め、Proxmox API に届いたときだけ `online`、届かない・まだ観測していないときは `unreachable` とする。保守中のホストと `unreachable` のホストは、`AllocationLedger.Allocate` が配置先から外す（`PlacementHost` の `Maintenance`・`Unreachable` を、adapter が保存済みの状態と観測から立てる。adapter は #10）。
  - 容量の変更は、ホストの取得（ロック）・割当済みの読み取り・保存を1つの transaction で行う。VM の予約も同じ割当台帳を同じロックと版の照合で更新するので、同時に確定した予約は版の競合になり、読み直した割当済みで再判定する。契約は `application/lending` の `HostStore` に書く。
  - 変更の成功は貸し手の操作として監査の記録に残す（`compute_host.update`）。
  - 提供ホストの保存先と Worker の観測の接続は [Issue #10](https://github.com/Pepper-Steak/PeppeSteak/issues/10)。接続までは 501 を返す。提供ホストの登録は構築時の手順（[インフラ構成](infrastructure.md#提供ホストの登録構築時)）。
- 貸し手の依頼で、貸出を一時停止・再開する（D-68）。
- 貸し手は、終了した貸出に残った VM を一覧し（`adminListLendingInstances`）、削除を依頼できる（`adminDeleteInstance`）。どちらも compute コンテキストで扱う。削除は終了した貸出の VM だけが対象で、それ以外は 409 `instance.lending_not_terminated`。受付は借り手の削除と同じ Operation と依頼キーの仕組みを使い、容量の解放と IP の冷却は Worker が削除を確認してから行う（D-46）。
- 貸し手は、貸出の一時停止・終了前に、その貸出の公開サービスを一覧できる（`adminListLendingEndpoints`）。publication コンテキストで扱い、保存された貸出 ID で絞り込み、反映途中や失敗した公開サービスも返す。貸出がなければ 404 `lending.not_found`、貸出が存在して公開サービスが0件なら `200 {"items":[]}` を返す。読み取り先を接続するまでは、貸し手の認可後に 501 `api.not_implemented` を返す（[Issue #211](https://github.com/Pepper-Steak/PeppeSteak/issues/211)）。
- API の契約は `api/openapi.yaml`、規約は [管理 UI 向け API](api.md)（D-90）。
- 組織の申請・取り下げ・承認・却下・作成・種類の変更、メンバーの招待・外すこと・除外、組織の管理者の指名と解除を受け付ける。誰ができるかは D-82。
- 組織に関する API の置き場所は [ADR](../adr/2026-11-20-organization-api.md) に従う。メンバーの管理は組織の管理者と貸し手の両方が行うので `/organizations/...` に置き、貸し手だけが行う承認・却下・GitHub の Org 連携を `/admin/organizations/...` に置く。

### 公開サービスの登録・解除受付

- 登録は、貸出・対象 VM・公開名を読み取ったトランザクションで確定する。公開名、必要な枠の予約、Endpoint、Operation、再送用の受付記録を一緒に保存する。保持済みの名前を同じ貸出で再利用するときは、すでに上限に数えた枠を使う（D-22）。
- 上限と保留中の名前を含む使用量は割当の保存側から受け取る。上限が未設定なら登録できない。冷却中の名前は保存済みの冷却終了時刻に達してから再利用でき、終了時刻が不明な間は登録できない。上限と冷却期間の決定は [Issue #30](https://github.com/Pepper-Steak/PeppeSteak/issues/30) で扱う。
- 登録受付時点では DNS・経路・TLS はすべて `pending` とする。共通の受付記録は `application/processmanager` の契約を使い、保存アダプターと外部サービスとの照合は [Issue #10](https://github.com/Pepper-Steak/PeppeSteak/issues/10) で接続する。
- 解除は保存済みの Endpoint の借り手を認可し、その Endpoint が属する貸出が有効かつ期限内で、進行中の Operation がない場合に受け付ける。一時停止と貸出終了時の外部処理は貸出側の Operation が行う（D-10、D-68）。
- 解除受付では Endpoint の進行中 Operation と受付記録を一緒に保存し、Endpoint・観測状態・公開名・上限の枠を保持する。再送は元の借り手としての権限を確認してから受付時の応答を返す。
- Worker は外部での解除完了を確認してから Endpoint を一覧・詳細から外し、貸出が続く間は公開名を同じ貸出の保留に移す。貸出終了時に公開名を冷却に移し、冷却終了時刻が未確定の間は再割り当てしない（D-22、[Issue #30](https://github.com/Pepper-Steak/PeppeSteak/issues/30)）。同じ VM・ポートを使う他の公開サービスが必要とする Firewall の許可は維持する。完了時の永続化と外部処理は [Issue #10](https://github.com/Pepper-Steak/PeppeSteak/issues/10) で接続する。

## SSH 公開鍵

- 受け付ける形式は OpenSSH の `ssh-ed25519` だけとする（F-13）。
- 鍵はパーサーで解析し、表記の種別と鍵データの中身がどちらも Ed25519 であることを確かめる。先頭の文字列だけでは判定しない。
- 他の種別、壊れたデータ、秘密鍵、形式外の入力は拒否する。
- 解析には `golang.org/x/crypto/ssh` などの外部パッケージを使う。そのため解析は infrastructure の adapter で行い、domain は解析済みの値（種別、鍵データ）を受け取って不変条件を守り、SHA256 fingerprint は鍵データから domain が計算する。
- fingerprint はすべての利用者の間で一意とする。同じ鍵が複数の利用者に紐付くと、踏み台や VM の鍵の照会で利用者を特定できないため。
- 公開鍵は管理 DB に保存し、VM の Cloud-Init、照会専用入口の応答、VM の鍵の照会の応答に使う。

[ssh-keygen と fingerprint](https://man.openbsd.org/ssh-keygen)。

## VM 台帳の保存

- VM の台帳は管理 DB の `compute_instances` に保存する（`infrastructure/compute`、マイグレーションの範囲は `compute`）。貸出と同じ DB を使う。
- 時刻の列は、貸出の表（`lending_*`）も含めて UTC の固定長の文字列（`2006-01-02T15:04:05.000000000Z` の形、小数9桁）で保存し、文字の順と時刻の順を一致させる。形はテーブルの CHECK 制約で守る。
- 現在つないであるのは読み取り（一覧・詳細・接続情報）だけである。確認済みの削除（`deleted_at`）は台帳から外れたものとして返さない。
- 接続情報の宛先は、VM が `awaiting_first_boot` か `ready` のときだけ返す。予約しただけの IP は返さない。踏み台の接続情報は起動設定から渡し、決まるまで空で、接続の状態は `preparing` になる（#169、#212）。
- VM の作成・変更の保存、テンプレート、ホスト、IP の割当は未接続である（#209 の続き）。

## 照会専用入口

- 踏み台から fingerprint を受け取り、その時点の状態から許可を生成して返す。応答の形式は [ネットワーク構成](network.md#照会型の接続許可) に書く。
- 生成には次の3つを使う。
  - identity: fingerprint から利用者と、所属の有効な組織
  - lending: 利用者の個人の貸出と、それらの組織の貸出のうち有効なもの
  - compute: 起動済みで、接続許可の条件を満たす VM と IP。ホスト鍵を受け取れなかった場合の条件は #32
- 3つは、それぞれのコンテキストが公開する application の契約を組み合わせる読み取り処理とする。
- 許可を保存しないので、同期・反映待ち・再照合は存在しない。復旧後も、終了した貸出の許可は返らない。
- 応答は読み取りだけで、鍵の一覧は返さない。
- 管理サービス VLAN の IP で待ち受け、接続元の IP が起動設定の踏み台の IP のときだけ応じる。それ以外には何も返さない。認証の秘密情報は使わない（D-83）。
- DB の読み取りは3秒で打ち切り、同時に処理する数に上限を置く。踏み台の照会コマンドが5秒で打ち切るので、それより長く処理を続けない。送り手は踏み台だけなので、送信元ごとの回数の制限は置かない。

## VM 向けの受付口

借り手の VM からの通信だけを受ける（D-16、D-81）。VM は送信元の IP で特定する。送信元の IP は `ipfilter` で詐称できない。

### ホスト鍵の受け取り

- 借り手の VM の cloud-init が `phone_home` で送る `pub_key_ed25519` を受け取る（D-16）。
- 送信元 IP から、「初回起動待ち」の Instance を特定できたときだけ、1回だけ受け付ける。それ以外は破棄する。
- 受け取った鍵は SHA256 fingerprint とともに Instance に保存し、接続案内に表示する。
- 解析は SSH 公開鍵と同じく infrastructure の adapter で行う。

### 鍵の照会

- VM の sshd がログインのたびに、提示された鍵の fingerprint を送ってくる（D-81）。
- 次をすべて満たすときだけ、その鍵の1行を `from="<踏み台の IP>" ssh-ed25519 <公開鍵>` の形で返す。それ以外は何も返さない。
  - 送信元の IP から、起動済みの Instance を特定できる。
  - その Instance の鍵の照会がオン。
  - その Instance の貸出が有効。
  - fingerprint の持ち主が、個人の貸出の本人か、組織の所属の有効なメンバー。
- 送信元の IP ごとに回数を制限する。
- 時刻・Instance・fingerprint・特定した利用者・返したかどうかを、アプリのログに記録する（D-75 で90日）。

## Worker

1. 未完了の Operation を取得する。
2. 対象の現在の状態と、前回の実行結果を確認する。
3. 未完了の段階だけを実行し、外部タスクの ID と結果を保存する。
4. 一時的な失敗は間隔を空けて再試行し、入力の不備は修正待ちとして表示する。
5. 起動時と定期的に、希望する状態と実際の状態の差を確認する。
6. 期限を過ぎた貸出を検出し、終了の Operation を作る。
7. 10分ごとに GitHub の Org を同期し、30日を過ぎた組織の申請を取り下げにする（D-79、D-80）。

起動時は、期限切れの貸出を管理 DB で終了処理中にし、Caddy の設定を反映してから、外部での終了処理と Proxmox・Route 53・Caddy の照合を続ける（D-48）。外部の段階を待たないので、提供ホストや回線が遅れて戻っても管理 UI は先に使える。

- Instance の希望する状態を Proxmox の `onboot` に写し、電源の操作より先に書き換える。起動は `onboot=1` → start、停止と貸出の終了は `onboot=0` → stop とする（D-47）。
- 照合では、電源の状態と `onboot` のずれを直す。VM の中からの shutdown は、提供ホストがオンラインのまま続けて停止を確認したときに、希望する状態を停止に合わせる。保守中の提供ホストでは判定しない（D-49）。
- 処理を回した時刻を一定の間隔で管理 DB に記録する。この時刻が古いと、API は Worker の停止を要対応に出す（D-50）。
- Caddy が動かしている設定と、管理 DB から生成した設定を30秒ごとに比べ、違っていれば反映し直す（D-51）。
- 一時停止では、公開を Caddy から外し、踏み台から VM への通信を遮断し、`onboot=0` にして VM を停止する。再開では、借り手が最後に選んだ電源の状態、公開、踏み台からの許可を戻す（D-68）。
- 停止の指示（SIGTERM）を受けたら新しい段階を始めず、実行中の段階の結果を保存して終える（D-52）。強制終了されても、外部の状態を照合して再開できる。

外部への変更は、初期は単一の Worker で直列に行う。Proxmox のタスクは投入と完了の確認を分け、完了を待つ間に他の処理を止めない。
Operation はメモリだけに置かない。
タイムアウトしたら、外部で処理が完了している可能性を確認してから再実行する。
再試行の直前に貸出の状態を確認し、終了した貸出の作成・起動・公開を進めない。

### Operation の進め方

状態・段階・再試行の決定は [ADR](../adr/2026-11-20-operation-contract.md)、段階の名前と順序は [`api/openapi.yaml`](../../api/openapi.yaml) の `OperationStepName`。

- Operation の保存は process manager（`application/processmanager`）が持つ。種類が lending・compute・publication にまたがるので、どのコンテキストの保存にも置かない。
- 各コンテキストは、業務上の変更と同じトランザクションで Operation と依頼キーを登録する。登録の port、受付記録、JSON 配列として正規化した依頼内容の照合、表示 DTO は process manager が公開する。依頼キーは利用者単位で共有し、別コンテキストの依頼に使ったキーも同じ保存先で拒否する。
- 現行の `lending_operation`・`lending_operation_receipts` は既存の貸出受付と Location の互換読取に限る。共通保存先への移行と Worker 接続は [Issue #10](https://github.com/Pepper-Steak/PeppeSteak/issues/10) で扱い、移行が完了するまでは `NewLegacyQueries` を使う。
- 借り手の一覧と個別の進捗は process manager の照会 port から読む。照会は保存した借り手の種別と ID を使い、段階と更新日時は保存済みの値を返す。共通の保存先がつながるまでは、接続済みの貸出・VM・公開サービスの照会で受付時の Location を利用でき、一覧は `501 api.not_implemented` を返す。共通の保存先への移行は [Issue #10](https://github.com/Pepper-Steak/PeppeSteak/issues/10) で扱う。
- 段階ごとに、状態・試行回数・外部タスク ID を保存する。
- 段階の処理は、その資源を持つコンテキストの application が公開する。Worker は、種類に登録された処理を順に呼ぶ。
- 段階を始める前に貸出の状態を確かめる。一時停止中は後処理の段階だけを進める（D-68）。貸出再開の受付で貸出を有効にし、電源・公開・踏み台の許可を戻す段階は、貸出が有効で期限内の間だけ進める。終了処理中・終了の貸出では、接続や公開を作る段階・戻す段階を進めず、Operation を `canceled` にする。
- 一時停止 Operation の段階は、一時停止中・終了処理中・終了の貸出で進める。再開受付で貸出が有効に戻った場合、以前の一時停止 Operation は実行前に打ち切る。終了 Operation と共通の段階名があるため、保存された Operation の種類も判定に使う。
- 再試行の受付では、同じ Operation の最初の未完了段階を `pending` に戻し、現在の停止理由を消す。成功済みの段階、外部タスク ID、試行回数、確認済みの結果は保持する。更新と再試行の受付記録は同じトランザクションで保存する。Worker の更新と中断した VM 作成の打ち切りも同じ Operation の更新競合を検出する。
- 再試行受付時にも同じトランザクションで貸出を読み、実行できない段階を Worker に伝える。受付の応答は `pending` とし、Worker は禁止された段階を実行せずに打ち切る。受付後に貸出が終了することもあるため、段階を始める直前に貸出を再確認する。公開の解除や貸出の終了など、契約済みの後処理は続けられる。保存先と Worker の接続は [Issue #10](https://github.com/Pepper-Steak/PeppeSteak/issues/10) で扱う。
- `terminate_lending` は、全段階を確認してから貸出を終了にする。

段階の処理が返す結果と、Worker の扱いは次のとおり。

| 結果 | Worker の扱い |
| --- | --- |
| 確認できた | 段階を成功にし、次の段階へ進む。最後の段階なら Operation を `succeeded` にする |
| 外部の完了を待っている | 外部タスク ID を保存し、次の周回で確認する。待つ間に他の Operation を進める |
| 一時的な失敗 | 間隔を空けて同じ段階を再試行する。上限に達したら Operation を `failed` にする |
| 入力や設定の不備 | Operation を `waiting_for_input` にする |

状態は次のように移る。`failed` と `waiting_for_input` は要対応に出す（D-50）。

| 今の状態 | 移る先 | きっかけ |
| --- | --- | --- |
| `pending` | `running` | Worker が最初の未完了の段階を始めた |
| `running` | `succeeded` | 全段階を確認した |
| `running` | `failed`・`waiting_for_input` | 段階が止まった |
| `pending`・`running` | `canceled` | 貸出の状態から、進めてはいけないと分かった |
| `failed`・`waiting_for_input` | `pending` | 再試行を受け付けた |

## 外部製品との連携

| 連携先 | 方針 |
| --- | --- |
| Proxmox | 提供ホストごとの API token。VM の作成・起動・停止、`onboot`、Cloud-Init、NIC の `rate` とディスクの上限（D-66）、VM の Firewall と IP set を操作する。TLS はホストごとの CA で検証し（D-61）、外部タスクの完了を確認する |
| Caddy | 管理 UI と、有効な貸出の全 Endpoint を含む設定を管理 DB から生成し、loopback の Admin API へ反映する。変更は直列化する。保存した設定での起動（`--resume`）は使わず、動いている設定を定期的に照合する（D-48、D-51） |
| IdP（Google・GitHub） | ログインと外部 ID の取得、外部のグループ（Workspace のドメイン・GitHub の Org のメンバー）の確認だけに使う。GitHub の Org のメンバーは、App の秘密鍵から作る installation token で読む。トークンは保存しない（D-77、D-78、D-80） |
| Route 53 | 公開名の CNAME の作成・削除と、反映・状態の確認（D-19）。CNAME の TTL は、頂点の A に揃えた起動設定の値（300、D-84）を使う。権限は [インフラ構成](infrastructure.md#worker-の権限) |
- Proxmox の API token には、pool `peppesteak` の VM と、その Firewall の操作に必要な権限だけを与える（D-60）。pool の外の VM は API から見えない。管理ホストの token は持たない。[Proxmox の API token](https://pve.proxmox.com/wiki/User_Management#pveum_tokens)。
- Proxmox の API の TLS は、Host に登録したそのホストの CA だけを信頼の起点にして、標準の検証で確かめる。検証を省く設定は持たない（D-61）。
- VM の Firewall の規則は、データセンターの security group を参照せず、VM ごとにすべて生成して照合する。各ホストのデータセンターの Firewall が有効かを起動時と定期的に読み、無効なホストは要対応に出して配置先から外す（D-62）。
- Caddy の `POST /load` は設定全体を置き換えるので、毎回すべてを生成する。反映の成功と、HTTPS が使えることは別に確認する。[Caddy API](https://caddyserver.com/docs/api)。
- Proxmox の VMID は作成時に採番し、VM の tags に Operation ID を付ける。タイムアウト後の再試行では、まず tags で既存の VM を探す。
- テンプレートからの複製には `full=1` を渡す。既定の linked clone にしない（D-65）。
- storage の使用率を定期的に読み、80%を超えたら要対応に出す（D-65）。
- Route 53 の `CREATE` は既存のレコードがあると失敗し、`DELETE` は名前・型・TTL・値が完全に一致する必要がある。再試行の前に `ListResourceRecordSets` で現状を確認し、期待どおりのレコードがあれば成功として扱う。[ChangeResourceRecordSets](https://docs.aws.amazon.com/Route53/latest/APIReference/API_ChangeResourceRecordSets.html)。
- 外部製品の型・エラー・状態は infrastructure の adapter の中で変換し、domain と application へ持ち込まない。

## ログと監査の記録

D-73〜D-76。置き場と保存期間は [インフラ構成](infrastructure.md#ログと記録)。

- アプリのログは `log/slog` の JSON を stdout に出す。
- 全行に `time`（UTC）・`level`・`msg`・`version`・`part` を付ける。
- 操作の結果を記録する行（アクセスログ、エラーの記録、監査の記録、起動・停止）には、さらに `request_id`（Operation の記録では Operation ID）・`user_id`・`source_ip`・`result` を付ける。
- 管理 API（`/api/v1/`）と画面の配信（`/console/`）は、どちらも `presentation/httprequest` の middleware で要求 ID（応答の `X-Request-ID`）と送信元の IP を決め、アクセスログを1要求1行で出す。認証で断った要求も1行出す。画面の配信と認証前に断った要求は `user_id` を空文字にする。
- handler の panic は管理 API の入口で 500 の problem にし、要求 ID と stack を付けて記録する。応答を書き始めた後の panic は接続を切り、アクセスログに `aborted` を付けて `error` で出す。`http.Server` 自身のエラーも slog に出す。
- 状態の知らせ（画面のビルドがない、要求 ID の生成の失敗など）には `result` を付けず、レベルで探す。
- `result` は操作の結果で、次の4値に固定する。レベルは `result` から決める（アクセスログと監査の行も同じ）。値は `application/outcome` の `Result` 型で、`result` キーの直書きは lint で禁止する。決定は [ADR](../adr/2026-12-01-log-result-values.md)。

| 値 | 意味 | 場面 | レベル |
| --- | --- | --- | --- |
| `success` | 完了した、または受け付けた | 2xx・3xx、監査の成功、起動・停止 | INFO |
| `rejected` | 要求の内容や対象の状態が原因で断った | 401・403 以外の 4xx | WARN |
| `denied` | 認証・認可・CSRF の検査で断った | 401・403 | WARN |
| `error` | サーバー側の想定外の失敗 | 5xx、起動・停止の失敗 | ERROR |

- 202 で受け付けた操作は `success`。その後の結果は Operation に残す（D-73）。
- 監査の記録の `Result` も同じ値を使い、理由は `reason` に書く。
- 監査の記録は管理 DB に追記だけで残す。ログインの成功と失敗、組織への招待なしの参加、ログアウト、認可と CSRF の検査での拒否、貸し手と組織の管理者の操作、組織の申請と取り下げ、組織への出入り、利用者の SSH 公開鍵の追加と削除、踏み台の照会の結果、ホスト鍵の受け付けと破棄、アプリの起動と停止を記録し、アプリのログにも出す。借り手の VM と公開の操作は Operation を記録とする。
- VM の鍵の照会は、アプリのログにだけ記録する（D-75 で90日）。
- セッションの検証子・cookie・招待のトークン・ID Token・秘密情報は記録しない。利用者が入力した値は長さを切り詰めて符号化する。記録に失敗してもアプリは止めない。
- domain は記録しない。application は注入した `*slog.Logger` を使い、監査の記録は port を通して保存する。
- 期間を過ぎた監査の記録と割当の履歴は、Worker が消す。

## 秘密情報

- Proxmox の API token、Route 53 用の AWS のアクセスキー、IdP のクライアントの認証情報（初期版は Google と GitHub App のクライアントシークレット、D-77）、GitHub App の秘密鍵（D-80）を、systemd の credentials で受け取る（D-54）。
- composition root で `$CREDENTIALS_DIRECTORY` から読み、infrastructure の adapter に渡す。domain と application へ持ち込まない。
- 値は専用の型で持ち、ログに出すと伏せ字になるようにする。
- 起動設定に書いた各秘密情報の期限か次の入れ替え日が30日以内なら、要対応に出す（D-55）。
- 置き場・入れ替え・漏えい時の手順は [インフラ構成](infrastructure.md#秘密情報)。

## 管理データ

| データ | 主な内容 |
| --- | --- |
| User | 貸し手かどうか、表示名、外部 ID（発行元と主体）と紐付けたときの IdP の表示名、登録した SSH 公開鍵と fingerprint |
| Invitation | 招待先（個人の借り手か組織）と User、役割、トークンのハッシュ、期限、使用済みかどうか（D-58） |
| Organization | 種類（招待制・GitHub の Org 連携）、名前、目的、状態（申請中・承認済み）と申請の日時、組織の管理者、メンバーと所属の経路・確かめた時刻、除外、連携した GitHub の Org の数値の ID と今の名前、Google のアカウントの扱いとドメイン、「Workspace 全体」から入った人が組織を作れるか（D-78〜D-82） |
| Lending | 借り手（個人か組織）、期限、状態（有効・一時停止・終了処理中・終了、D-68） |
| AllocationLedger | 提供ホストごとの貸出容量、貸出ごとの割当上限、予約、IP の状態（空き・予約・使用中・予備・冷却中と終了時刻）、IP をいつからいつまでどの VM が使ったかの履歴（D-67）、版番号 |
| Host | 提供ホスト、API の接続先と CA 証明書（D-61）、使ってよい node・storage・bridge、保守中かどうか（D-49）、データセンターの Firewall を確かめた結果と時刻（D-62） |
| Instance | 借り手、ホスト、VMID、テンプレート、サイズ、予約の ID、ホスト鍵と fingerprint、作成から削除までの段階、鍵の照会のオン・オフ（D-81）、希望する状態と観測した状態 |
| PublicName | 名前、保持する貸出、使用中・保留・冷却中（終了時刻）、いつからいつまでどの貸出が持っていたかの履歴（D-67） |
| Endpoint | 借り手、公開名、Instance、ポート、DNS・経路・TLS の状態 |
| Operation | 依頼者（Worker が始めたものは無し）、種類、対象、借り手と貸出、状態、段階ごとの状態・試行回数・外部タスク ID、止まった段階と理由、依頼キー |
| Session | 利用者、識別子、検証子の SHA-256、作成時刻、最後に操作した時刻（D-57） |
| AuditRecord | 時刻、利用者か system、送信元の IP、操作、対象、結果、リクエスト ID（D-73） |
- 管理 DB は SQLite とし、クエリは sqlc で型付き Go コードを生成する（[ADR](../adr/2026-12-11-persistence-strategy.md)）。ドライバは pure Go の `modernc.org/sqlite` とし、CGO なしでビルドする（D-53）。具体的な schema は #23。
- sqlc の生成型・Queries は各コンテキストの `infrastructure` adapter の中に閉じ込め、`domain` と `application` へ持ち込まない。
- コンテキストと集約を分けた query package を使い、集約をまたぐ JOIN を避ける。1集約1トランザクションの境界を守る。
- `AllocationLedger` の版番号の検査では、`UpdateOneID` ではなく `WHERE` 条件に現在の版番号を含めて更新し、更新件数が 0 件なら競合として扱う。
- マイグレーションは SQL ファイルを正本として版管理し、sqlc の schema 入力は実際の migration runner で一時 DB に適用した結果から生成する。ファイルはバイナリに埋め込み、起動時に適用する。適用の規則は [インフラ構成](infrastructure.md#マイグレーション)（D-53）。
- Repository のテストでは実 SQLite（`:memory:` 等）を使い、導出された SQL が制約・楽観ロック・対象分離を満たすことを検証する。
