# バックエンド方針案

更新日: 2026-10-05 / 状態: 設計たたき台

Backendは、貸し手が定めた割当と権限の範囲で、借り手のVM・公開サービスの状態を管理する。
貸出開始・利用・終了を、Proxmox・接続制御・PowerDNS・Caddyへ反映する。
初期はAPIとWorkerを一つのアプリケーション内で動かす構成案とする。
全体の責任分担は[アーキテクチャ全体](architecture.md)を参照する。

## 実装構造

Go 1.27 の雛形として、既存の `backend/internal/` の区分を利用する。
各層の下を identity / lending / compute / publication に分け、DDD の集約と依存方向を守る。
集約境界・port・非同期処理の方針は [DDD と依存関係](ddd.md)を参照する。アプリケーションのライブラリは未選定。

| 区分 | 責任 |
| --- | --- |
| presentation | HTTP API、入力の受け取り、認証情報の取得、応答 |
| application | VM操作とWeb公開の手順、認可、Operationの進行 |
| domain | Instance・Endpoint・IP割当・上限・状態のルール |
| infrastructure | DB、Proxmox/PowerDNS/Caddyクライアント、時刻・ログ |

外部APIの具体的な型と認証情報をdomainへ持ち込まず、applicationが定義するportをinfrastructureで実装する。
presentationはapplication、applicationはdomainへ依存し、infrastructureはapplication/domainへ依存する。
`cmd/PeppeSteak/main.go`で具体的な実装を組み立てる。Workerもapplicationのユースケースを呼ぶ。
不変条件と状態遷移は集約で守り、認可・transaction・容量予約の調整はapplicationで行う。
HTTP DTO・DBの行・domainのEntityは別の型とし、境界で明示的に変換する。

## APIの責任

- ログインした貸し手・借り手の権限を確認する。
- VM・Endpoint・Operationの割当先を検証し、他の借り手の対象は一覧・詳細・変更とも許可しない。
- CPU・メモリ・ディスク・VM数の割当上限、提供ホストの容量、名前の重複を検証する。
- 公開対象を管理下のVMと許可ポートに限定する。
- 作成・起動・停止・公開・貸出終了の依頼をOperationとして永続化する。
- 一覧・詳細では、希望する状態と観測した状態・取得時刻を返す。

長い処理は受付後にOperation IDを返す案とする。画面はそのIDで進捗を取得する。
同じ依頼の再送を識別し、外部製品への二重作成を避ける。
認証方式と具体的なAPIパスは、利用者管理と画面設計を決めてから定義する。

認可は画面で操作を隠すだけでなく、対象IDを受け取るAPIごとに検証する。
リソースIDの推測や直接指定でも権限を回避できないことを検証する。
[OWASPのオブジェクト単位の認可](https://api-security.owasp.org/editions/2023/en/0xa1-broken-object-level-authorization/)。

借り手の上限と提供ホストの容量は、作成中の予約を含めて整合性を保って更新する。
管理ホストは提供ホストの登録対象から外し、既存の個人用VMを操作対象に含めない。

## SSH公開鍵の検証

初期の許可形式はOpenSSH形式の `ssh-ed25519` とする。
公開鍵を専用のパーサーで解析し、表記された鍵種別と内部の鍵データが一致するEd25519公開鍵であることを検証する。
先頭文字列だけの判定にはせず、他の鍵種別、壊れたデータ、秘密鍵、登録形式外の入力は拒否する。

公開鍵は借り手に紐付けて保存し、貸出VMのCloud-Initと提供用踏み台の借り手アカウントへ反映する。画面で識別できるようSHA256 fingerprintを保持する案とする。
秘密鍵は借り手の端末で生成・保持する。鍵種別の例外対応は、必要性と対象を別途決める。
[OpenSSHの鍵形式とfingerprint](https://man.openbsd.org/ssh-keygen)。

## 管理データ

| データ | 主な内容 |
| --- | --- |
| User | 貸し手・借り手の識別、認証との対応、利用権限、割当上限、登録SSH公開鍵 |
| Host | 提供ホストID、API接続先、許可するnode/storage/bridge、貸出容量と予約 |
| Instance | 割当先の借り手、提供ホスト/node/VMID、テンプレート・サイズ、貸出状態、希望・観測状態 |
| IPAllocation | 内部IP、割当先、予約・使用・解放待ちの区別 |
| 踏み台の接続許可 | 借り手・踏み台アカウント・対象Instance・内部IP/SSHポート、希望する許可と反映結果 |
| DNS更新許可 | 更新主体、対象VM・許可FQDN、AAAA更新の権限と失効状態、IPv6・最終反映時刻 |
| Endpoint | 割当先の借り手、FQDN、Instance、port/protocol、DNS・経路・TLS状態 |
| Operation | 依頼者、種類、対象、段階、外部タスクID、試行回数、失敗理由 |

管理DBはSQLiteで始める候補。PowerDNSのSQLiteとは独立させる。
DNSやCaddyの設定はこのデータから生成するが、製品固有のSOAやTLS設定は各製品の設定として保持する。

## Workerと再照合

1. 永続化された未処理Operationを取得する。
2. 対象の現在の状態と、前回の実行結果を確認する。
3. 未完了の段階だけを実行し、外部タスクの結果を保存する。
4. 一時的な失敗は間隔を空けて再試行し、入力不備は修正待ちとして表示する。
5. 起動時・定期的な再照合で、希望する状態との差を確認する。

初期は単一Workerで外部への変更を直列に処理する案。Operationはメモリ内だけに置かない。
外部APIのタイムアウトでは、作成が完了している可能性を調べてから再実行する。
初回の再照合で未登録の既存VMを削除するような動作は行わず、明示的に管理下に登録したリソースを対象とする。
貸出終了後は、残った作成・起動・公開処理を再試行して利用を復活させない。Workerでも現在の貸出状態を確認する。

貸出終了は、借り手の操作・接続権限とEndpointを解除し、VMの停止・隔離を確認する処理として実装する案。
踏み台では対象の新規接続許可を外し、既存転送を切断して確認する。公開鍵の削除だけでは解除完了としない。
切断・停止・隔離のいずれかが未完了なら終了処理中として保持し、許可と既存転送が残らないことを確認してからIPを解放・再利用する。
VM・ディスクの削除は別の処理とし、データ処置と実際の容量解放を追跡する。

## 踏み台との同期

管理ホスト上の専用踏み台VMへ、借り手アカウント・Ed25519公開鍵・割当VMのSSH転送先制限を反映する。
転送先は貸出状態とInstance/IPAllocationから生成し、借り手が任意のIP・ポートを指定して追加できる形にはしない。
接続許可の希望状態と反映結果を保存し、VM作成時は隔離と踏み台設定の完了後に接続可能として表示する。

同期用の専用管理経路と最小限の更新権限を用意する。API/agentなどの方式は未決。
踏み台VMのライフサイクルは貸し手が管理し、Workerへ管理ホストのProxmox操作権限は渡さない。
復旧・再試行時も現在の貸出状態から許可を生成し、終了済みの借り手やVMへの許可を復活させない。

## VMごとのAAAA更新

各VMのDDNSクライアントから、AAAA更新だけを受け付ける専用入口を設ける案とする。
applicationで更新主体・許可FQDN・レコード種別・VMとのIPv6の対応を検証し、infrastructureのPowerDNS adapterへ反映を依頼する。
貸出VMの更新許可は現在の貸出状態と照合し、終了時には資格情報を失効させる。失効後の依頼と、古い更新処理の再試行は反映しない。

管理VMと踏み台VMは貸し手が登録する更新主体として扱い、貸出用Instanceや提供ホストに登録する必要はない。
貸出VMからCaddyの共有入口・他のVMのAAAA、A・NS・TXTなどを変更できない形にする。証明書用TXT更新を追加する場合は別の権限として設計する。
PowerDNS API keyは管理サービスだけで保持し、更新専用の資格情報をVMごとに払い出す。
同じIPv6の再報告は重複変更を避け、反映結果と更新時刻を保存する。prefix変更時の検証・古いAAAAの処置・再試行間隔は具体化が必要。

Web入口のAは既存DDNSと連携し、AAAAは管理VMから報告された値を使う。
Endpointの作成・再照合ではWeb名のCNAMEなど対象RRsetだけを更新し、DDNSが更新した入口や他VMのAAAAを古い設定で上書きしない。

## 外部製品との連携

| 連携先 | 方針 |
| --- | --- |
| Proxmox | 提供ホストごとの専用API token、必要な権限、TLS検証。外部タスクの完了も確認 |
| 提供用踏み台 | 借り手アカウント・公開鍵・転送先制限の同期と、解除対象の既存転送の切断。同期方式は未決 |
| ネットワーク制御 | 踏み台と割当VMの経路・隔離を反映・解除。VPN/Firewallの連携方式は未決 |
| PowerDNS | HTTP APIで管理対象RRsetを更新。専用DBを直接変更しない |
| 既存DDNS | Web入口Aへの更新を連携。既存処理での直接更新または結果の反映の方式は未確認 |
| Caddy | JSON設定を生成してAdmin APIへ反映。共通設定と全Endpointを含め、変更を直列化 |

Proxmox tokenはユーザーとtokenの権限に基づくため、必要権限を実際の操作に合わせて設定する。
[Proxmox API token文書](https://github.com/proxmox/pve-docs/blob/master/pveum.adoc#api-tokens)。

PowerDNSのRRset更新・削除はZones APIを使う。
[PowerDNS Zones API](https://doc.powerdns.com/authoritative/http-api/zone.html)。

Caddyの `POST /load` は設定を置き換えるため、他の公開サービスや管理画面の設定を含めた生成を行う。
設定更新が成功しても、アプリの到達性とTLSの準備完了は別に確認する。
[Caddy API](https://caddyserver.com/docs/api)。

公開解除・VM回収で途中失敗した場合は、残った経路・DNS・VM・IP予約をOperationに記録する。
削除済みという表示を、外部製品での削除確認より先に確定させない。
