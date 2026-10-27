# バックエンド

更新日: 2026-10-26 / 状態: 設計たたき台

API、Worker、照会専用入口、ホスト鍵の受付口、外部製品との連携を扱う。
処理の流れは [アーキテクチャ](architecture.md#処理の流れ)、層とコンテキストは [DDD と依存関係](ddd.md) を正本とする。

## 実行単位

初期は1つの Go のプロセスで、次の4つを動かす。

- API（管理 UI 向け）
- Worker（Proxmox・Caddy・Route 53 への反映、期限の検出、再照合）
- 照会専用入口（踏み台向け）
- ホスト鍵の受付口（借り手の VM 向け）

照会専用入口とホスト鍵の受付口は、管理 UI 向けの API とは別の listener で待ち受ける。そうすることで、踏み台や借り手の VM から他の API へ届かないようにする。
依存の組み立ては `cmd/PeppeSteak` で行う。HTTP ルーティングは標準の `net/http` と oapi-codegen の生成コード（D-77）。
UI のビルド結果とマイグレーションの SQL はバイナリに埋め込み、管理 UI も同じプロセスから配る（D-52）。配置と更新は [インフラ構成](infrastructure.md#管理-vm-の配置と更新)。

## ログインと認可

- 管理 UI のログインは外部 IdP の OIDC で行う（D-09、IdP は Q-01）。パスワード・メール認証・passkey は実装しない。
- 利用者は、外部 ID（`iss` と `sub` の組）を User に紐付けて識別する。紐付けのない外部 ID はログインさせない。メールアドレスは保存しない（D-58）。
- 認可は、画面で操作を隠すだけで済ませず、対象 ID を受け取る API ごとに検証する。
  - 他の借り手の VM・Endpoint・Operation は、一覧・詳細・変更のいずれでも返さない。
  - [OWASP のオブジェクト単位の認可](https://owasp.org/API-Security/editions/2023/en/0xa1-broken-object-level-authorization/)。
- 借り手の操作は、貸出が有効で期限内のときだけ受け付ける。

### 外部の認証

認証の手段は差し替え・追加できる形にする（D-59）。

| 層 | 責任 |
| --- | --- |
| domain（identity） | 外部 ID（発行元と主体の Value Object）、User と外部 ID の紐付け、招待。OIDC を知らない |
| application（identity） | 「外部の認証」の port（ログインの開始と、戻ってきた結果から確かめた外部 ID と表示名を返す）。招待の受け入れ、ログイン、ログアウトのユースケース |
| infrastructure | OIDC の adapter。Authorization Code フローと PKCE、`state`・`nonce`・`iss` と ID Token の検証、クライアントの認証（可能なら `private_key_jwt`） |
| presentation | IdP ごとのログインとコールバックの URL。IdP ごとに別のコールバック URL を使う |

- IdP は起動設定で追加する。別の認証手段を足すときは、同じ port を実装する adapter を足す。
- 招待・ログイン・セッション・認可は、どの認証手段で確かめたかに依存させない。
- [OWASP の OAuth2 Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/OAuth2_Cheat_Sheet.html)。

### 招待

- 貸し手が画面で招待リンクを発行し、自分の連絡手段で渡す。製品はメールを送らない（D-58）。
- 受け取った人がリンクを開いて IdP でログインすると、その外部 ID を招待先の User に紐付ける。既存の User への招待なら、外部 ID を追加する。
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
- ログアウト・貸出の終了・利用者の登録解除・外部 ID の紐付けの解除で、DB からセッションを消す。
- セッションを含む応答は `Cache-Control: no-store` にする。ログには識別子だけを出す。

[OWASP のセッション管理](https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html)。

## API の責任

- 上限・容量・公開名（形式・予約名・重複）・対象ポートを検証する。
- VM の作成・起動・停止・削除、公開・解除、貸出終了の依頼を Operation として保存し、ID を返す。
- 依頼キーで再送を識別し、同じ依頼を二重に実行しない。
- 一覧・詳細では、希望する状態と、観測した状態・取得時刻を分けて返す。
- 貸し手には要対応の一覧を返す（対象は D-50）。
- 貸し手の依頼で、貸出を一時停止・再開する（D-68）。
- API の契約は `api/openapi.yaml`、規約は [管理 UI 向け API](api.md)（D-77）。

## SSH 公開鍵

- 受け付ける形式は OpenSSH の `ssh-ed25519` だけとする（F-13）。
- 鍵はパーサーで解析し、表記の種別と鍵データの中身がどちらも Ed25519 であることを確かめる。先頭の文字列だけでは判定しない。
- 他の種別、壊れたデータ、秘密鍵、形式外の入力は拒否する。
- 解析には `golang.org/x/crypto/ssh` などの外部パッケージを使う。そのため解析は infrastructure の adapter で行い、domain は解析済みの値（種別、鍵データ）を受け取って不変条件を守り、SHA256 fingerprint は鍵データから domain が計算する。詳細は [DDD](ddd.md#集約と不変条件)。
- fingerprint はすべての借り手の間で一意とする。同じ鍵が複数の借り手に紐付くと、踏み台で借り手を特定できないため。
- 公開鍵は管理 DB に保存し、VM の Cloud-Init と照会専用入口の応答に使う。

[ssh-keygen と fingerprint](https://man.openbsd.org/ssh-keygen)。

## 照会専用入口

- 踏み台から fingerprint を受け取り、その時点の状態から許可を生成して返す。応答の形式は [ネットワーク構成](network.md#照会型の接続許可) に書く。
- 生成には次の3つを使う。
  - identity: fingerprint から借り手
  - lending: 有効な貸出
  - compute: 起動済みで、接続許可の条件を満たす VM と IP。ホスト鍵を受け取れなかった場合の条件は Q-21
- 3つは、それぞれのコンテキストが公開する application の契約を組み合わせる読み取り処理とする。
- 許可を保存しないので、同期・反映待ち・再照合は存在しない。復旧後も、終了した貸出の許可は返らない。
- 応答は読み取りだけで、鍵の一覧は返さない。認証方式と上限時間は Q-05。

## ホスト鍵の受付口

- 借り手の VM の cloud-init が `phone_home` で送る `pub_key_ed25519` を受け取る（D-16）。
- 送信元 IP から、「初回起動待ち」の Instance を特定できたときだけ、1回だけ受け付ける。それ以外は破棄する。
- 受け取った鍵は SHA256 fingerprint とともに Instance に保存し、接続案内に表示する。
- 解析は SSH 公開鍵と同じく infrastructure の adapter で行う。

## Worker

1. 未完了の Operation を取得する。
2. 対象の現在の状態と、前回の実行結果を確認する。
3. 未完了の段階だけを実行し、外部タスクの ID と結果を保存する。
4. 一時的な失敗は間隔を空けて再試行し、入力の不備は修正待ちとして表示する。
5. 起動時と定期的に、希望する状態と実際の状態の差を確認する。
6. 期限を過ぎた貸出を検出し、終了の Operation を作る。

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

## 外部製品との連携

| 連携先 | 方針 |
| --- | --- |
| Proxmox | 提供ホストごとの API token。VM の作成・起動・停止、`onboot`、Cloud-Init、NIC の `rate` とディスクの上限（D-66）、VM の Firewall と IP set を操作する。TLS はホストごとの CA で検証し（D-61）、外部タスクの完了を確認する |
| Caddy | 管理 UI と、有効な貸出の全 Endpoint を含む設定を管理 DB から生成し、loopback の Admin API へ反映する。変更は直列化する。保存した設定での起動（`--resume`）は使わず、動いている設定を定期的に照合する（D-48、D-51） |
| OIDC IdP | ログインと subject の取得だけに使う |
| Route 53 | 公開名の CNAME の作成・削除と、反映・状態の確認（D-19）。権限は [インフラ構成](infrastructure.md#worker-の権限) |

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

- アプリのログは `log/slog` の JSON を stdout に出す。時刻（UTC）・版・部分・リクエスト ID か Operation ID・利用者の ID・送信元の IP・結果を入れる。
- 監査の記録は管理 DB に追記だけで残す。ログインの成功と失敗、ログアウト、認可と CSRF の検査での拒否、貸し手の操作、踏み台の照会の結果、ホスト鍵の受け付けと破棄、アプリの起動と停止を記録し、アプリのログにも出す。借り手の VM と公開の操作は Operation を記録とする。
- セッションの検証子・cookie・招待のトークン・ID Token・秘密情報は記録しない。利用者が入力した値は長さを切り詰めて符号化する。記録に失敗してもアプリは止めない。
- domain は記録しない。application は注入した `*slog.Logger` を使い、監査の記録は port を通して保存する。
- 期間を過ぎた監査の記録と割当の履歴は、Worker が消す。

## 秘密情報

- Proxmox の API token、Route 53 用の AWS のアクセスキー、OIDC のクライアントの認証情報（`private_key_jwt` の秘密鍵かクライアントシークレット）を、systemd の credentials で受け取る（D-54）。
- composition root で `$CREDENTIALS_DIRECTORY` から読み、infrastructure の adapter に渡す。domain と application へ持ち込まない。
- 値は専用の型で持ち、ログに出すと伏せ字になるようにする。
- 起動設定に書いた各秘密情報の期限か次の入れ替え日が30日以内なら、要対応に出す（D-55）。
- 置き場・入れ替え・漏えい時の手順は [インフラ構成](infrastructure.md#秘密情報)。

## 管理データ

| データ | 主な内容 |
| --- | --- |
| User | 貸し手・借り手の区別、表示名、外部 ID（発行元と主体）と紐付けたときの IdP の表示名、登録した SSH 公開鍵と fingerprint |
| Invitation | 招待先の User と役割、トークンのハッシュ、期限、使用済みかどうか（D-58） |
| Lending | 借り手、期限、状態（有効・一時停止・終了処理中・終了、D-68） |
| AllocationLedger | 提供ホストごとの貸出容量、貸出ごとの割当上限、予約、IP の状態（空き・予約・使用中・予備・冷却中と終了時刻）、IP をいつからいつまでどの VM が使ったかの履歴（D-67）、版番号 |
| Host | 提供ホスト、API の接続先と CA 証明書（D-61）、使ってよい node・storage・bridge、保守中かどうか（D-49）、データセンターの Firewall を確かめた結果と時刻（D-62） |
| Instance | 借り手、ホスト、VMID、テンプレート、サイズ、予約の ID、ホスト鍵と fingerprint、希望する状態と観測した状態 |
| PublicName | 名前、保持する貸出、使用中・保留・冷却中（終了時刻）、いつからいつまでどの貸出が持っていたかの履歴（D-67） |
| Endpoint | 借り手、公開名、Instance、ポート、DNS・経路・TLS の状態 |
| Operation | 依頼者、種類、対象、依頼キー、段階、外部タスク ID、試行回数、失敗理由 |
| Session | 利用者、識別子、検証子の SHA-256、作成時刻、最後に操作した時刻（D-57） |
| AuditRecord | 時刻、利用者か system、送信元の IP、操作、対象、結果、リクエスト ID（D-73） |

- 管理 DB は SQLite とし、スキーマ定義とクエリには Ent を使う（D-34）。ドライバは pure Go の `modernc.org/sqlite` とし、CGO なしでビルドする（D-53）。具体的な schema は Q-08。
- Ent の生成型・Client・Tx は `infrastructure` の adapter の中に閉じ込め、`domain` と `application` へ持ち込まない。
- 集約をまたぐ `Edge` は張らず、ID のフィールドで参照する（D-34）。集約間の JOIN が自動導出されないようにし、1集約1トランザクションの境界を守る。
- `AllocationLedger` の版番号の検査では、`UpdateOneID` ではなく `WHERE` 条件に現在の版番号を含めて更新し、更新件数が 0 件なら競合として扱う。
- マイグレーションは Ent のスキーマから golang-migrate の形式の SQL ファイルを生成して版管理し、導出された DDL を確認できるようにする（D-34）。ファイルはバイナリに埋め込み、起動時に適用する。適用の規則は [インフラ構成](infrastructure.md#マイグレーション)（D-53）。
- Repository のテストでは実 SQLite（`:memory:` 等）を使い、導出された SQL が制約・楽観ロック・対象分離を満たすことを検証する。
