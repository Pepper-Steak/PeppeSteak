# アーキテクチャ全体

更新日: 2026-10-15 / 状態: 設計たたき台

目的と完成条件は [PRD](../PRD.md)、前提・決定・未決事項は [前提と決定の記録](../decisions.md) を参照する。
ここに書く構成は設計であり、実機には未構築。

## 資料の分担

各トピックの正本は1か所に置き、他の資料はリンクで参照する。

| トピック | 正本 |
| --- | --- |
| 構成、リソース、処理の流れ、公開名と DNS | この資料 |
| 実機、配置、HTTPS、保存と復旧、停止の影響 | [インフラ構成](infrastructure.md) |
| VLAN、通信制御、Proxmox Firewall、踏み台 | [ネットワーク構成](network.md) |
| API、Worker、外部製品との連携 | [バックエンド](backend.md) |
| 画面と状態表示 | [フロントエンド](frontend.md) |
| コンテキスト、集約、層の依存 | [DDD と依存関係](ddd.md) |

## 構成

管理 VM に、管理 UI・Backend・Worker・管理 DB・Caddy をまとめる。踏み台は同じ管理ホスト上の別の VM とする。
借り手の VM は提供ホスト2台に置く。管理ホストは VM の配置先にしない。

```mermaid
flowchart LR
    Owner[貸し手] -->|HTTPS| Caddy
    Borrower[借り手] -->|HTTPS| Caddy
    Borrower -->|SSH / ProxyJump| Bastion
    Visitor[公開サービスの利用者] -->|HTTPS| Caddy
    API -->|OIDC| IdP[外部 IdP]

    subgraph ManagementHost[管理ホスト / 既存の Proxmox]
        subgraph Management[管理 VM]
            Caddy[Caddy] --> UI[管理 UI]
            Caddy --> API[Backend API]
            API --> DB[(管理 DB)]
            Worker[Worker] <--> DB
            Worker -->|Admin API / loopback| Caddy
            Lookup[照会専用入口] --> DB
            Updater[edge AAAA 更新処理]
        end
        Bastion[踏み台 VM / OpenSSH] -->|鍵の照会| Lookup
        Personal[既存の個人用 VM / 対象外]
    end

    Worker -->|Proxmox API| PVE1[提供ホスト1 / OptiPlex 9020]
    Worker -->|Proxmox API| PVE2[提供ホスト2 / OptiPlex 3070]
    PVE1 --> VM1[借り手の VM]
    PVE2 --> VM2[借り手の VM]
    Bastion -->|TCP 22 のみ| VM1
    Bastion -->|TCP 22 のみ| VM2
    Caddy -->|登録したポート| VM1
    Caddy -->|登録したポート| VM2

    DDNS[既存 DDNS] -->|頂点の A| R53[Route 53 / tukushityann.net]
    Updater -->|edge の AAAA| R53
```

| 部分 | 責任 |
| --- | --- |
| 管理 UI | 貸し手の登録・割当・終了、借り手の VM・公開の操作、状態と進捗の表示 |
| Backend API | ログイン、対象単位の認可、上限・期限・入力の検証、依頼の永続化 |
| Worker | Proxmox と Caddy への反映、結果の確認、再試行、期限の検出 |
| 管理 DB | 借り手、貸出、提供ホスト、容量予約、VM、IP、公開設定、処理履歴 |
| 照会専用入口 | 踏み台からの鍵の照会に応じ、その時点の貸出状態から許可を返す |
| Caddy | 管理 UI と公開サービスの TLS 終端、証明書の取得・更新、転送 |
| 踏み台 | 借り手の SSH 認証と、自分の VM の 22番への転送だけを許可する。状態を持たない |
| Proxmox | VM・ディスク・NIC と、VM の NIC ごとの Firewall |
| Route 53 | `tukushityann.net` の権威 DNS。製品からは操作しない |
| edge AAAA 更新処理 | 管理 VM の IPv6 を `edge` の AAAA へ反映する運用スクリプト。製品の機能ではない |

Frontend は Backend API だけを使う。Proxmox・Caddy の認証情報はブラウザと借り手の VM へ渡さない。

## 公開名と DNS

DNS は Route 53 の `tukushityann.net` ゾーンで完結させ、公開・解除のたびに DNS を変更しない（D-03、D-04、D-05）。
IPv6 の到達性は上流の方式（Q-15）に依存する。

```dns
tukushityann.net.            A      <自宅の公開 IPv4>             ; 既存 DDNS が更新する
edge.iaas.tukushityann.net.  A      ALIAS tukushityann.net.       ; Route 53 alias
edge.iaas.tukushityann.net.  AAAA   <管理 VM の IPv6>             ; edge AAAA 更新処理が書く
jump.iaas.tukushityann.net.  A      ALIAS tukushityann.net.       ; 踏み台。AAAA は置かない
*.iaas.tukushityann.net.     CNAME  edge.iaas.tukushityann.net.
```

- 名前（`edge`・`jump`）は例で、確定は Q-04。
- Route 53 の alias は、同じホストゾーン内にある同じ型のレコードを参照できる。参照先の TTL を使う。[Route 53 の alias](https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/resource-record-sets-choosing-alias-non-alias.html)。
- ワイルドカードは、明示したレコードを持つ名前には適用されない。`jump` は A だけを持つので、AAAA の問い合わせには何も返さず、踏み台への SSH は IPv4 になる。[RFC 4592](https://www.rfc-editor.org/rfc/rfc4592)。
- 登録していない名前も `edge` に解決される。Caddy は登録された名前にだけ応答し、証明書を取得する。
- 公開名に使えない予約名（`edge`、`jump`、管理 UI の名前など）を Backend で管理する。

## 主なリソース

| リソース | 内容 |
| --- | --- |
| 貸出 (Lending) | 借り手に対する上限と期限。状態は有効・終了処理中・終了 |
| VM (Instance) | 提供ホスト・VMID・サイズ・内部 IP、希望する状態と観測した状態 |
| IP 割当 (IPAllocation) | 借り手用サブネット内の IP。予約・使用中・冷却中・空きを区別する |
| 公開サービス (Endpoint) | 公開名と、VM 内ポートの対応。経路と TLS の状態 |
| 処理 (Operation) | 作成・起動・停止・公開・終了などの依頼。段階、外部タスク ID、試行回数、失敗理由 |

1台の VM に複数の公開サービスを登録できる。公開を解除しても VM は残る。VM を停止しても公開名は保持し、Caddy は応答を返せない状態になる。
集約の境界と不変条件は [DDD と依存関係](ddd.md) で定める。

## 処理の流れ

外部製品への変更は Worker が非同期に行う。API は依頼を受け付けると Operation の ID を返し、画面はその ID で進捗を取得する。

### VM 作成

1. 借り手の権限、貸出が有効で期限内であること、上限、テンプレート、サイズを検証する。
2. 配置先のホストを選び、容量・VMID・IP を同じトランザクションで予約する。
3. VM と Operation を保存する。
4. Proxmox でテンプレートから VM を作り、Cloud-Init で SSH 公開鍵と IP を設定する。
5. VM の NIC の Firewall を設定してから起動する。設定内容は [ネットワーク構成](network.md#proxmox-firewall)。
6. 起動を確認したら、踏み台の照会結果にこの VM を含め、接続可能と表示する。

[Proxmox の Cloud-Init](https://pve.proxmox.com/wiki/Cloud-Init_Support)。Web アプリの配置は借り手が行う。

### Web 公開

1. 権限、貸出の状態、公開名（形式・予約名・重複）、対象の VM とポートを検証する。
2. Endpoint と Operation を保存する。
3. Proxmox Firewall で、Caddy から VM の対象ポートへの通信を許可する。
4. 全 Endpoint と管理 UI を含む Caddy の設定を生成して反映する。
5. IPv4・IPv6 のそれぞれで HTTPS の応答と証明書を確認してから、利用可能と表示する。

Caddy の設定反映が成功しても、証明書の取得はその後に非同期で進む。反映の成功だけで利用可能とは判定しない。[Caddy の自動 HTTPS](https://caddyserver.com/docs/automatic-https)。
解除は逆の順で行う。Caddy の経路を外してから、Firewall の許可を外す。

### 貸出の終了

貸し手の操作か、Worker による期限到来の検出で始まる（D-10）。

1. 貸出を終了処理中にする。この時点から、借り手の新しい操作と踏み台の新規認証は拒否される。
2. 借り手の全 Endpoint を Caddy から外す。
3. 踏み台から VM への通信を Firewall で遮断し、VM を停止する。
4. IP を冷却中にする。冷却期間を過ぎるまで再割当しない。
5. すべての段階を確認してから、貸出を終了と表示する。

確立済みの SSH 接続を閉じる仕組みは [ネットワーク構成](network.md#貸出終了時の既存接続) に書く（D-11）。
ディスクは削除まで容量を使用中として数える。削除は貸し手の別の操作とし、保持期間は Q-10。

## 失敗時の方針

Proxmox と Caddy を一括で更新するトランザクションは持たない。
各段階の結果を保存し、希望する状態と実際の状態を照合して、未完了の段階だけを再実行する。

- タイムアウトしたら、外部側の結果を確認してから再試行する。
- VM の作成後に公開が失敗しても、VM を作り直したり自動で削除したりせず、失敗した段階を表示する。
- 再試行の直前に貸出の状態を確認する。終了した貸出の処理は、接続や公開を復活させずに打ち切る。
- 管理下に登録していない VM には触れない。
