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
依存の組み立ては `cmd/PeppeSteak` で行う。HTTP ルーティングは標準の `net/http` と oapi-codegen の生成コード（D-46）。

## ログインと認可

- 管理 UI のログインは外部 IdP の OIDC で行う（D-09、IdP は Q-01）。
- IdP の subject と、貸し手が登録した User を対応付ける。登録のないアカウントはログインさせない。
- 認可は、画面で操作を隠すだけで済ませず、対象 ID を受け取る API ごとに検証する。
  - 他の借り手の VM・Endpoint・Operation は、一覧・詳細・変更のいずれでも返さない。
  - [OWASP のオブジェクト単位の認可](https://owasp.org/API-Security/editions/2023/en/0xa1-broken-object-level-authorization/)。
- 借り手の操作は、貸出が有効で期限内のときだけ受け付ける。

### セッションと CSRF

管理 UI（`iaas.tukushityann.net`）と借り手のアプリ（`*.iaas.tukushityann.net`）は、ブラウザから見て同一サイトになる。
SameSite cookie だけでは、借り手のアプリからの CSRF と cookie の上書きを防げないので、次を必須とする（D-17）。

- セッション cookie は名前に `__Host-` を付け、`Secure`・`HttpOnly`・`Path=/` とし、`Domain` を指定しない。
- 状態を変える要求では、`Origin` が `https://iaas.tukushityann.net` と完全一致すること、`Sec-Fetch-Site` が `same-origin` であることを検査する。`same-site` は拒否する。
- `__Host-` の付かない同名の cookie は読まない。
- 紹介ページは静的な内容だけにし、借り手が書いた内容を同じオリジンに載せない。
- 借り手のアプリが大量の cookie を仕込むと、管理 UI へのリクエストのヘッダーが大きくなりすぎて開けなくなりうる。既知の制約とする。

[OWASP の CSRF 対策](https://cheatsheetseries.owasp.org/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.html)。

## API の責任

- 上限・容量・公開名（形式・予約名・重複）・対象ポートを検証する。
- VM の作成・起動・停止・削除、公開・解除、貸出終了の依頼を Operation として保存し、ID を返す。
- 依頼キーで再送を識別し、同じ依頼を二重に実行しない。
- 一覧・詳細では、希望する状態と、観測した状態・取得時刻を分けて返す。
- API の契約は `api/openapi.yaml`、規約は [管理 UI 向け API](api.md)（D-46）。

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

外部への変更は、初期は単一の Worker で直列に行う。Proxmox のタスクは投入と完了の確認を分け、完了を待つ間に他の処理を止めない。
Operation はメモリだけに置かない。
タイムアウトしたら、外部で処理が完了している可能性を確認してから再実行する。
再試行の直前に貸出の状態を確認し、終了した貸出の作成・起動・公開を進めない。

## 外部製品との連携

| 連携先 | 方針 |
| --- | --- |
| Proxmox | 提供ホストごとの API token。VM の作成・起動・停止、Cloud-Init、VM の Firewall と IP set を操作する。TLS を検証し、外部タスクの完了を確認する |
| Caddy | 管理 UI と全 Endpoint を含む設定を管理 DB から生成し、loopback の Admin API へ反映する。変更は直列化する |
| OIDC IdP | ログインと subject の取得だけに使う |
| Route 53 | 公開名の CNAME の作成・削除と、反映・状態の確認（D-19）。権限は [インフラ構成](infrastructure.md#worker-の権限) |

- Proxmox の API token には、提供ホストの VM と Firewall の操作に必要な権限だけを与える。管理ホストの token は持たない。[Proxmox の API token](https://pve.proxmox.com/wiki/User_Management#pveum_tokens)。
- Caddy の `POST /load` は設定全体を置き換えるので、毎回すべてを生成する。反映の成功と、HTTPS が使えることは別に確認する。[Caddy API](https://caddyserver.com/docs/api)。
- Proxmox の VMID は作成時に採番し、VM の tags に Operation ID を付ける。タイムアウト後の再試行では、まず tags で既存の VM を探す。
- Route 53 の `CREATE` は既存のレコードがあると失敗し、`DELETE` は名前・型・TTL・値が完全に一致する必要がある。再試行の前に `ListResourceRecordSets` で現状を確認し、期待どおりのレコードがあれば成功として扱う。[ChangeResourceRecordSets](https://docs.aws.amazon.com/Route53/latest/APIReference/API_ChangeResourceRecordSets.html)。
- 外部製品の型・エラー・状態は infrastructure の adapter の中で変換し、domain と application へ持ち込まない。

## 管理データ

| データ | 主な内容 |
| --- | --- |
| User | 貸し手・借り手の区別、IdP の subject、登録した SSH 公開鍵と fingerprint |
| Lending | 借り手、期限、状態 |
| AllocationLedger | 提供ホストごとの貸出容量、貸出ごとの割当上限、予約、IP の状態（空き・予約・使用中・予備・冷却中と終了時刻）、版番号 |
| Host | 提供ホスト、API の接続先、使ってよい node・storage・bridge |
| Instance | 借り手、ホスト、VMID、テンプレート、サイズ、予約の ID、ホスト鍵と fingerprint、希望する状態と観測した状態 |
| PublicName | 名前、保持する貸出、使用中・保留・冷却中（終了時刻） |
| Endpoint | 借り手、公開名、Instance、ポート、DNS・経路・TLS の状態 |
| Operation | 依頼者、種類、対象、依頼キー、段階、外部タスク ID、試行回数、失敗理由 |

- 管理 DB は SQLite とし、スキーマ定義とクエリには Ent を使う（D-34）。具体的な schema とマイグレーションの適用手順は Q-08。
- Ent の生成型・Client・Tx は `infrastructure` の adapter の中に閉じ込め、`domain` と `application` へ持ち込まない。
- 集約をまたぐ `Edge` は張らず、ID のフィールドで参照する（D-34）。集約間の JOIN が自動導出されないようにし、1集約1トランザクションの境界を守る。
- `AllocationLedger` の版番号の検査では、`UpdateOneID` ではなく `WHERE` 条件に現在の版番号を含めて更新し、更新件数が 0 件なら競合として扱う。
- マイグレーションは Ent のスキーマから SQL ファイルを生成して版管理し、導出された DDL を確認できるようにする（D-34）。
- Repository のテストでは実 SQLite（`:memory:` 等）を使い、導出された SQL が制約・楽観ロック・対象分離を満たすことを検証する。
