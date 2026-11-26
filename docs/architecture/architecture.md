# アーキテクチャ全体

状態: 設計たたき台

目的と完成条件は [PRD](../PRD.md)、事実・決定・未決事項は [索引](../decisions.md) から対象別の事実、ADR、GitHub Issues を参照する。
ここに書く構成は設計であり、実機には未構築。

## 資料の分担

各トピックの正本は1か所に置き、他の資料はリンクで参照する。

| トピック                                                                                                                                                       | 正本                              |
| -------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------- |
| 構成、リソース、処理の流れ、公開名と DNS                                                                                                                       | この資料                          |
| 実機、配置、提供ホストの準備、検証環境、HTTPS、Route 53 の設定、管理 VM の配置と更新、秘密情報、ログと記録、悪用への対応、保存と復旧、再起動と停電、停止の影響 | [インフラ構成](infrastructure.md) |
| VLAN、通信制御、Proxmox Firewall、踏み台                                                                                                                       | [ネットワーク構成](network.md)    |
| 管理 UI 向け API の契約と規約                                                                                                                                  | [管理 UI 向け API](api.md)        |
| Worker、外部製品との連携                                                                                                                                       | [バックエンド](backend.md)        |
| 画面と状態表示                                                                                                                                                 | [フロントエンド](frontend.md)     |
| コンテキスト、集約、層の依存                                                                                                                                   | [DDD と依存関係](ddd.md)          |

## 構成

管理 VM に、管理 UI・Backend・Worker・管理 DB・Caddy をまとめる。管理 UI・Backend・Worker は1つのバイナリで配る（D-52）。踏み台は同じ管理ホスト上の別の VM とする。
借り手の VM は提供ホスト3台に置く（D-39）。管理ホストは PeppeSteak 専用とし、VM の配置先にしない（D-38）。
計画メンテナンス時は、管理用 VM 一式を貸し手の PC の Hyper-V VM `Hyper-Proxmox` 内へ手動で退避する（D-43、D-44）。手順と成立条件は [管理ホストの計画メンテナンス](infrastructure.md#管理ホストの計画メンテナンス) を参照する。
図では提供ホストを2台だけ描く。

```mermaid
flowchart LR
    Owner[貸し手] -->|HTTPS| Caddy
    Borrower[借り手] -->|HTTPS| Caddy
    Borrower -->|SSH / ProxyJump| Bastion
    Visitor[公開サービスの利用者] -->|HTTPS| Caddy
    API -->|OIDC・OAuth 2.0| IdP[外部 IdP（Google・GitHub）]
    Worker -->|GitHub の Org の同期| IdP

    subgraph ManagementHost[管理ホスト / PowerEdge T110 II]
        subgraph Management[管理 VM]
            Caddy[Caddy] --> UI[管理 UI]
            Caddy --> API[Backend API]
            API --> DB[(管理 DB)]
            Worker[Worker] <--> DB
            Worker -->|Admin API / loopback| Caddy
            Lookup[照会専用入口] --> DB
            VMGate[VM 向けの受付口] --> DB
        end
        Bastion[踏み台 VM / OpenSSH] -->|鍵の照会| Lookup
        Resolver[フルリゾルバの VM]
        Logger[記録用の VM]
    end

    Worker -->|Proxmox API| PVE1[提供ホスト1 / OptiPlex 9020]
    Worker -->|Proxmox API| PVE2[提供ホスト2 / OptiPlex 3070]
    PVE1 --> VM1[借り手の VM]
    PVE2 --> VM2[借り手の VM]
    Bastion -->|TCP 22 のみ| VM1
    Bastion -->|TCP 22 のみ| VM2
    Caddy -->|登録したポート| VM1
    Caddy -->|登録したポート| VM2
    Caddy -->|既存のサービスの名前| Existing[既存のサービス / 10.98.38.3]
    VM1 -->|phone_home・鍵の照会| VMGate
    VM2 -->|phone_home・鍵の照会| VMGate

    DDNS[既存 DDNS] -->|頂点の A| R53[Route 53 / tukushityann.net]
    Worker -->|公開名の CNAME| R53
```

| 部分            | 責任                                                                                                                         |
| --------------- | ---------------------------------------------------------------------------------------------------------------------------- |
| 管理 UI         | 紹介ページ、貸し手の登録・割当・終了、組織の申請と管理、借り手の VM・公開の操作、状態と進捗の表示、貸し手への要対応の表示    |
| Backend API     | ログイン、対象単位の認可、上限・期限・入力の検証、依頼の永続化                                                               |
| Worker          | Proxmox・Caddy・Route 53 への反映、結果の確認、再試行、期限の検出、GitHub の Org の同期（D-80）                              |
| 管理 DB         | 利用者、組織、貸出、割当台帳、提供ホスト、VM、公開名、公開設定、処理履歴                                                     |
| 照会専用入口    | 踏み台からの鍵の照会に応じ、その時点の貸出と組織の所属から許可を返す                                                         |
| VM 向けの受付口 | 借り手の VM が初回起動時に送る SSH ホスト公開鍵を受け取り（D-16）、VM の sshd からのログインのたびの鍵の照会に答える（D-81） |
| Caddy           | 管理 UI・公開サービス・既存のサービス（D-25）の TLS 終端、証明書の取得・更新、転送                                           |
| 踏み台          | 借り手の SSH 認証と、自分の VM の 22番への転送だけを許可する。状態を持たない                                                 |
| Proxmox         | VM・ディスク・NIC と、VM の NIC ごとの Firewall                                                                              |
| Route 53        | `tukushityann.net` の権威 DNS。製品は公開名の CNAME だけを書く                                                               |

Frontend は Backend API だけを使う。Proxmox・Caddy・AWS の認証情報はブラウザと借り手の VM へ渡さない。

## 公開名と DNS

DNS は Route 53 の `tukushityann.net` ゾーンで完結させる（D-03）。初期版は IPv4 だけで公開する（D-21）。

```dns
tukushityann.net.             A      <自宅の公開 IPv4>          ; 既存 DDNS が更新する
iaas.tukushityann.net.        A      ALIAS tukushityann.net.    ; 紹介ページ・管理 UI・共有入口（D-20）
jump.iaas.tukushityann.net.   A      ALIAS tukushityann.net.    ; 踏み台
xygame.iaas.tukushityann.net. CNAME  iaas.tukushityann.net.     ; 公開名の例。Worker が作成・削除する（D-19）
```

- 管理 UI は `https://iaas.tukushityann.net` に置き、`/console/` 以下を管理画面とする（D-17）。
- 公開名の CNAME の参照先を `iaas.tukushityann.net` にまとめ、`edge` のような別の入口名は置かない。
- 公開名は `iaas.tukushityann.net` の直下の1ラベルとする。英小文字・数字・ハイフンで63文字以内、先頭と末尾のハイフンと `xn--` で始まる名前は不可。
- 予約名（`jump`、`stg`、`www`、`mail`、`admin`、`api` など）は Backend で管理し、公開名に使わせない。`stg` は検証環境に使う（D-72）。
- 登録していない名前は NXDOMAIN になる。否定応答は、SOA の TTL と minimum の短い方だけキャッシュされる。
- SOA の TTL と minimum、公開名の CNAME の TTL は、頂点の A の TTL（300）に揃える（D-84）。公開の前に引かれた名前も、公開してから5分以内に引けるようになる。
- Route 53 の alias は、同じホストゾーン内にある同じ型のレコードを参照でき、参照先の TTL を使う。[Route 53 の alias](https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/resource-record-sets-choosing-alias-non-alias.html)。
- ゾーンの変更と Worker の権限は [インフラ構成](infrastructure.md#route-53) に書く。

## 主なリソース

| リソース                    | 内容                                                                                                                               |
| --------------------------- | ---------------------------------------------------------------------------------------------------------------------------------- |
| 組織 (Organization)         | 借り手になる利用者のまとまり。招待制の組織と GitHub の Org 連携の組織、組織の管理者、メンバーと所属の経路（D-79〜D-82）            |
| 貸出 (Lending)              | 借り手（個人か組織）と期限。状態は有効・一時停止・終了処理中・終了（D-68）                                                         |
| 割当台帳 (AllocationLedger) | 提供ホストごとの貸出容量、貸出ごとの割当上限、予約、IP の状態（D-18）                                                              |
| VM (Instance)               | 提供ホスト・VMID・サイズ・使用する予約、ホスト鍵、作成から削除までの段階、鍵の照会のオン・オフ（D-81）、希望する状態と観測した状態 |
| 公開名 (PublicName)         | 名前と、使用中・保留・冷却中の状態（D-22）                                                                                         |
| 公開サービス (Endpoint)     | 公開名と、VM 内ポートの対応。DNS・経路・TLS の状態                                                                                 |
| 処理 (Operation)            | 作成・起動・停止・公開・終了などの依頼。対象と借り手、状態、段階、外部タスク ID、試行回数、止まった段階と理由                      |
- 1台の VM に複数の公開サービスを登録できる。公開を解除しても VM は残る。
- VM を停止しても公開名は保持し、Caddy は応答を返せない状態になる。
- IP の状態は、空き・予約・使用中・予備・冷却中。貸出中に削除された VM の IP は、その貸出の予備に戻る（D-15）。借り手による自分の VM の削除は D-37、削除時の資源処理の詳細は #29。
- VM が Proxmox 上に残っている間、その IP は停止中や貸出の終了後も使用中のままにする（D-46）。
- VM の希望する状態は、借り手が最後に選んだ起動・停止とし、Proxmox の `onboot` に写す。VM の中からの shutdown も停止として扱う（D-47）。
- 集約の境界と不変条件は [DDD と依存関係](ddd.md) で定める。

## 処理の流れ

外部製品への変更は Worker が非同期に行う。API は依頼を受け付けると Operation の ID を返し、画面はその ID で進捗を取得する。
Operation は、その借り手として操作できる利用者と貸し手が見られる。

### VM 作成

1. 依頼者が個人の貸出の本人か組織の所属の有効なメンバーであること、貸出が有効で期限内であること、テンプレート、サイズを検証する。
2. 割当台帳で、借り手の上限・ホストの容量・IP をまとめて検査し、予約する。IP は貸出の予備を優先して使う。
3. VM と Operation を、予約と同じトランザクションで保存する。
4. Proxmox で VMID を採番し、テンプレートから full clone で VM を作る（D-65）。VM の tags に Operation ID を付ける。
5. Cloud-Init で、SSH 公開鍵（個人の貸出なら本人、組織ならその時点で所属の有効なメンバー全員のもの）と IP を設定する。後から入ったメンバーの鍵は、ログインのたびの鍵の照会で届ける（D-81）。
6. VM の NIC の Firewall を設定し、`onboot=1` にしてから起動する（D-47）。設定内容は [ネットワーク構成](network.md#proxmox-firewall)。
7. 起動後、VM が `phone_home` で送るホスト鍵を受け取り、借り手に fingerprint を表示する。受け取れなかった場合の接続可否と再送方法は #32。

[Proxmox の Cloud-Init](https://pve.proxmox.com/wiki/Cloud-Init_Support)。Web アプリの配置は借り手が行う。

### Web 公開

1. 権限、貸出の状態、公開名（形式・予約名・他人の使用中や保留中との重複）、対象の VM とポートを検証する。
2. 公開名・Endpoint・Operation を保存する。
3. Proxmox Firewall で、Caddy から VM の対象ポートへの通信を許可する。
4. Route 53 に CNAME を作成し、変更が反映済み（`INSYNC`）になるまで待つ。
5. 有効な貸出の全 Endpoint、管理 UI、既存のサービスへの転送を含む Caddy の設定を生成して反映する。
6. Caddy がその名前の証明書を取得したことを確認してから、利用可能と表示する。

- DNS を Caddy より先に反映する。Caddy は設定の反映直後に ACME の検証を始めるため。
- Caddy の設定反映が成功しても、証明書の取得はその後に非同期で進む。反映の成功だけで利用可能とは判定しない。[Caddy の自動 HTTPS](https://caddyserver.com/docs/automatic-https)。
- 管理 VM の中からの確認は、外部から届くことの確認にならない。外部からの到達は [PRD の Web 公開の完成条件](../PRD.md#lending-and-usage) に沿って確かめる。
- 解除は逆の順で行う。Caddy の経路を外し、CNAME を削除し、Firewall の許可を外す。公開名は保留にする（D-22）。

### 貸出の終了

貸し手の操作か、Worker による期限到来の検出で始まる（D-10）。

1. 貸出を終了処理中にする。この時点から、借り手の新しい操作と踏み台の新規認証は拒否される。
2. 借り手の全 Endpoint を Caddy から外し、CNAME を削除する。
3. 踏み台から VM への通信を Firewall で遮断し、`onboot=0` にしてから VM を停止する（D-47）。
4. 公開名と、削除済みの VM の IP を冷却中にする。冷却期間を過ぎるまで、他の借り手へ割り当てない。残っている VM の IP は、Worker が VM の削除を確認してから冷却中にする（D-46）。
5. すべての段階を確認してから、貸出を終了と表示する。

- 確立済みの SSH 接続を閉じる仕組みは [ネットワーク構成](network.md#貸出終了時の既存接続) に書く（D-11）。
- ディスクは削除まで容量を使用中として数える。削除は貸出の終了とは別の操作とし、終了した貸出に残った VM は貸し手が削除できる（[ADR](../adr/2026-11-19-lender-management-api.md)）。保持期間と Worker による自動の削除は #26。

### 貸出の一時停止と再開

悪用が分かったときなどに、貸し手が行う（D-68）。

1. 貸出を一時停止にする。この時点から、借り手の新しい操作と踏み台の新規認証は拒否される。
2. 借り手の全 Endpoint を Caddy から外す。CNAME と公開名は残す。
3. 踏み台から VM への通信を Firewall で遮断し、`onboot=0` にしてから VM を停止する。
4. 再開では、借り手が最後に選んだ電源の状態（D-47）、公開、踏み台からの許可を戻す。

- ディスク・IP・公開名・容量の予約は保持する。期限は止まらず、一時停止中に期限が来れば終了する。

## 失敗時の方針

Proxmox・Caddy・Route 53 を一括で更新するトランザクションは持たない。
各段階の結果を保存し、希望する状態と実際の状態を照合して、未完了の段階だけを再実行する。

- タイムアウトしたら、外部側の結果を確認してから再試行する。VM は tags の Operation ID で、CNAME は名前と値で確認する。
- VM の作成後に公開が失敗しても、VM を作り直したり自動で削除したりせず、失敗した段階を表示する。
- 再試行の直前に貸出の状態を確認する。終了した貸出の処理は、接続や公開を復活させずに打ち切る。
- 管理下に登録していない VM と DNS のレコードには触れない。
- 再試行で直らない失敗と Worker の停止は、貸し手の画面の「要対応」に出す。製品から通知は送らない（D-50）。
