# アーキテクチャ全体

更新日: 2026-10-05 / 状態: 設計たたき台

## 設計の基準

PeppeSteakは、信頼できる少人数が利用する自宅IaaSの管理システム。
Proxmox VEを実行基盤として、VMの作成・起動停止と、WebサービスのDNS・HTTPS公開を初期機能とする。
詳しい利用目的と初期スコープは[PRD](../PRD.md)を参照する。

構想の根拠は2026-10-05の会話と[共有会話](https://chatgpt.com/share/6ac32e5e-dc98-83ee-9e17-e14717502566)。
`self hosted IaaS.md` の古い構想から要件・技術選定を引き継いでいない。
以下の構成は提案であり、実環境に構築済みという意味ではない。

## 前提と候補の区別

| 状態 | 項目 | 内容 |
| --- | --- | --- |
| 確認済み | 利用者・初期機能 | 少人数、VM作成・起動停止、WebのDNS・HTTPS公開 |
| 確認済み | 実行基盤 | Proxmox VE |
| 共有会話の前提 | DNS委任 | DDNSを持つ `tukushityann.net` に `iaas.tukushityann.net` をNS委任 |
| 候補 | 権威DNS | PowerDNS Authoritative + gsqlite3 |
| 候補 | 公開入口 | Caddy、ドメインごとのHTTPSとリバースプロキシ |
| 提案 | 管理アプリ | UI + Backend API + 永続化した非同期処理 |
| 提案 | 初期配置 | 管理サービス用VM 1台と、利用者用VM群 |
| 未決 | アプリの技術 | Go / TypeScriptを想定できる雛形があるが、構成ファイルは未設定 |

PowerDNSはゾーンを操作するREST APIと、APIの読み書きに対応するSQLite backendを持つ。
APIでDNSを明示的に管理したい用途に合う候補とする。
[PowerDNS HTTP API](https://doc.powerdns.com/authoritative/http-api/index.html)、[gsqlite3](https://doc.powerdns.com/authoritative/backends/generic-sqlite3.html)。

CaddyはAdmin APIで設定を更新でき、自動HTTPSを提供する。
ドメインと転送先を管理アプリから指定する構成の候補とする。
[Caddy API](https://caddyserver.com/docs/api)、[Automatic HTTPS](https://caddyserver.com/docs/automatic-https)。

## 全体構成案

管理の経路と、公開Webサービスの通信経路を分けて考える。
初期配置ではPowerDNS、Caddy、Backendを同じ管理サービス用VMに置き、外部製品の管理APIはそのVM内に閉じる。

```mermaid
flowchart LR
    Operator[利用者 / 管理者] -->|管理LAN / VPN| UI[管理UI]
    UI --> API[Backend API]
    API --> DB[(管理DB)]
    Worker[Worker / 状態の再照合] <--> DB
    Worker -->|管理ネットワーク / API| PVE[Proxmox VE]
    Worker -->|VM内のローカルAPI| PDNS[PowerDNS Authoritative]
    Worker -->|VM内のローカルAPI| Caddy[Caddy]
    PVE -->|作成・起動・停止| VM[利用者VM / Webアプリ]

    Resolver[外部DNSリゾルバ] --> Parent[親ゾーンの権威DNS]
    Parent -.->|iaas.tukushityann.net を委任| PDNS
    Resolver -->|UDP / TCP 53| PDNS
    Browser[外部ブラウザ] -->|HTTPS / 公開IP| Caddy
    Caddy -->|内部IPとアプリのポート| VM
```

親ゾーンのDNS事業者は未確認。共有会話の回答にあるRoute 53を採用済みとは扱わない。
管理UI/APIへのアクセスは管理LAN・VPNに限定する案とし、公開Webサービスとは別のアクセス制御を設ける。

## 各部分の責任

| 部分 | 担当すること |
| --- | --- |
| Frontend | 利用者の入力、VMと公開サービスの状態、処理の進捗・履歴 |
| Backend API | 認証・認可、所有者・上限・入力の検証、希望する状態の保存 |
| Worker | Proxmox・PowerDNS・Caddyへの反映、結果の確認、再試行 |
| 管理DB | 所有者、VM識別子、IP割当、公開名と転送先、操作履歴 |
| Proxmox | VM・仮想ディスク・仮想NICを実際に管理 |
| PowerDNS | 委任された公開ゾーンの権威応答とDNSデータの保存 |
| Caddy | TLS終端、証明書管理、Webリクエストの転送 |
| 親ゾーン / DDNS | 自宅の公開アドレスの追従と、子ゾーンへの委任 |

Frontendから外部製品の管理APIを直接呼び出さない。
管理DBとPowerDNSのDBは別の保存先にし、DNS変更はPowerDNS APIを通す。

## VMと公開サービスを別のリソースにする

- **Instance**: Proxmox上のVM。所有者、node/VMID、サイズ、内部IP、希望・観測状態を管理する。
- **Endpoint**: 公開名と、Instance内のアプリケーションのポートの対応。DNS・経路・TLSの状態を管理する。
- **Operation**: 作成・起動・停止・公開などの処理。進捗、外部タスクID、失敗と再試行の情報を保存する。

1台のVMに複数のEndpointを割り当てられるモデルにする。
VMを作るだけでは公開せず、公開を解除してもVMは残す。
VM停止時は名前と割当を保持し、公開経路を停止する案とする。再起動後はアプリの到達を確認して公開を再開する。

## DNSと転送先の関係

公開Web名はCaddyへ到達する公開アドレスに解決させる。
VMの内部IPはCaddyの転送先として保持する。

```text
公開DNS:  app01.iaas.tukushityann.net. CNAME tukushityann.net.
DDNS:     tukushityann.net. A/AAAA <到達可能な自宅の公開アドレス>
転送設定: app01.iaas.tukushityann.net → http://10.10.20.123:8080
```

これはDDNSへの追従を集約するための例。ゾーン頂点の名前を公開に使う場合など、CNAMEを使えないケースは別途設計する。
インターネット向けのWeb名にVMの内部IPを返す構成は、今回の公開経路と一致しない。
実際のDNSレコードと外部到達性は[インフラ構成](infrastructure.md)で具体化する。

## 処理の流れ

### VM作成

1. 所有者、サイズ、テンプレート、SSH鍵を検証する。
2. VMIDと内部IPを予約し、InstanceとOperationを保存する。
3. ProxmoxでテンプレートからVMを作成し、ネットワーク・SSH鍵を設定する。
4. 外部タスクの完了と起動状態を確認して、結果を保存する。

Cloud-Init対応テンプレートを使う案とする。Webアプリの配置は利用者が行う。
[Proxmox Cloud-Init文書](https://github.com/proxmox/pve-docs/blob/master/qm-cloud-init.adoc)。

### Web公開

1. 所有者、公開名の重複、対象VM・ポート、アプリの到達性を検証する。
2. EndpointとOperationを保存し、PowerDNSに公開名を登録する。
3. 名前解決を確認し、Caddyにドメインと転送先を登録する。
4. 証明書と外部HTTPSの到達性を確認して、利用可能として表示する。

DNS設定・経路設定・TLS準備は別の段階として表示する。Caddy APIの成功だけでHTTPSの完成と判定しない。
証明書取得はバックグラウンドで進むためである。
[Caddyの証明書処理](https://caddyserver.com/docs/automatic-https#errors)。

### 公開解除・VM回収

公開解除はCaddyの経路を先に外し、その後DNSレコードを削除する。
VM削除を提供する場合は、関連Endpointの解除完了後にVMを削除し、最後にIPを解放する。
DNSのキャッシュが残る期間はあるため、IP・公開名の再利用ルールを決める。

## 失敗時の方針

Proxmox・PowerDNS・Caddyを一括で更新する共通トランザクションは持たない構成とする。
各段階の結果を保存し、希望する状態と実際の状態を照合して未完了の段階を再実行する。

タイムアウト時は外部側の結果を確認してから再試行する。
例えばVM作成済みでDNS登録に失敗しても、VMを重複作成したり自動削除したりせず、失敗箇所を表示する。
Caddy設定の変更はWorkerで直列化し、管理画面を含む共通設定を保持する。

## 未決事項と決める順番

| 優先 | 未決事項 | 決定に必要な情報 |
| --- | --- | --- |
| 1 | 実機構成と容量 | Proxmoxノード数、CPU・RAM・ディスク、既存VM、余剰容量 |
| 1 | 外部公開の成立条件 | IPv4/IPv6、NAT・回線制約、53/80/443到達性、既存サービスのポート使用 |
| 1 | VMネットワーク | bridge/VLAN、IP範囲、DHCPとの分離、管理ネットワークへの制限 |
| 2 | 利用者と認証 | 既存IdPの有無、ローカル認証またはOIDC、管理者権限 |
| 2 | テンプレートとサイズ | Linuxイメージ、Cloud-Init、SSH接続、容量上限 |
| 2 | 実装技術 | Backend言語、Frontendフレームワーク、管理DB |
| 2 | 復旧とバックアップ | 保存先、頻度、許容する停止時間・データ損失 |
| 3 | 拡張 | LXC、専用NS名、外部セカンダリDNS、複数ノード・HA |

まず既存VMのWeb公開でDNS・HTTPS経路を検証し、その後VMの払い出しを接続する実装順を提案する。
初期版の目標は両方を提供することとし、検証順と提供範囲を混同しない。
