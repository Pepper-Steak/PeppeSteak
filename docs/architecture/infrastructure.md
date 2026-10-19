# インフラ構成

更新日: 2026-10-19 / 状態: 設計たたき台

実機の配置、公開入口、HTTPS、Route 53 の設定、保存と復旧、停止の影響を扱う。
機器の仕様は [前提と決定の記録](../decisions.md) の F-05〜F-08、通信制御は [ネットワーク構成](network.md) を参照する。

## 配置

```text
IX3315（ルータ）
├─ IPv4 TCP 80/443         → 管理 VM / Caddy ─→ 既存のサービス（10.98.38.3）
└─ IPv4 TCP 187            → 踏み台 VM / TCP 22

管理ホスト（i3-8100 / 32GB / SSD 512GB / 既存の Proxmox）
├─ 既存の個人用 VM（対象外）
├─ 管理 VM（新設）
│  ├─ Caddy
│  ├─ 管理 UI + Backend API + Worker + 照会専用入口 + ホスト鍵の受付口
│  └─ 管理 DB（SQLite）
├─ 踏み台 VM（新設）
│  └─ OpenSSH
└─ フルリゾルバの VM（新設、配置の案は Q-25）

提供ホスト1（OptiPlex 9020 / i7-4770K / 32GB）→ Proxmox VE → 借り手の VM
提供ホスト2（OptiPlex 3070 / i5-9500T / 32GB / SSD 256GB）→ Proxmox VE → 借り手の VM
```

- 管理 VM と踏み台 VM は貸し手が作る。PeppeSteak は管理ホストの VM を操作せず、管理ホストの Proxmox 認証情報も持たない。
- 管理 VM・踏み台 VM の OS とサイズは Q-02。
- DNS は PeppeSteak 用に新設するフルリゾルバを使う（D-30）。時刻源は PeppeSteak の内部に必ず置き（D-31）、置き場所と提供方法は Q-24。
- 提供ホストは Proxmox API を個別に登録する。クラスタ化は前提にしない。Proxmox VE の版は Q-20。
- 管理 DB は SQLite とする（D-34）。Caddy の Admin API は管理 VM の loopback だけで待ち受ける。
- 自宅の IPv4 の 80/443 は、現在 10.98.38.3 の既存のサービスへ転送している（F-19）。Caddy へ切り替え、既存のサービスは Caddy から転送する（D-25）。踏み台は TCP 187 で公開する（D-28）。
- 配線と VLAN は [ネットワーク構成](network.md#機器の役割)（D-26、D-27）。

## 構築先の要件

上の配置は自宅での構成。他の環境に構築するときに満たす必要があるものを、機種によらない形で示す。
構築の自動化は将来の展望（D-23）で、支援する範囲は Q-23。

| 対象 | 要件 |
| --- | --- |
| ルータ | 業務用相当（D-24）。VLAN、VLAN 間のルーティングと通信制御（IPv4）、借り手 VLAN からの IPv4 NAT と宛先ポートでの遮断、公開 IPv4 の TCP 80/443 と踏み台の SSH の転送、外部から内部 VLAN への IPv6 通信の遮断 |
| スイッチ | 各ホストまで VLAN の trunk を通せること。ルータが直接収容できれば不要 |
| 回線 | IPv4 のポート転送ができる公開 IPv4。固定でなくてもよく、DDNS で追従する |
| ホスト | Proxmox VE。管理 VM・踏み台 VM を置くホストと、借り手の VM を置く提供ホスト |
| DNS | Route 53 で管理するドメイン（D-03） |
| ログイン | OIDC に対応した外部 IdP（D-09） |

自宅の IX3315 の設定は、この要件を満たす参考例として扱う。
初期版では、将来の自動化を妨げないよう次の形にする（設計の提案）。

- 環境ごとに異なる値は、コードに書かず、起動設定か管理 DB に置く。
  - 起動設定: ドメイン、借り手用サブネットと IP の範囲、ホスト鍵の受付口の URL、踏み台の公開名とポート、IdP、既存のサービスへの転送（名前と転送先）。
  - 管理 DB: 提供ホストの接続先と貸出容量、テンプレート（貸し手が画面で登録する）。
- 構築の道具（将来の IaC）が扱うのは、動かない基盤だけにする。
  - 道具が扱うもの: ゾーンの固定のレコード、IAM、Proxmox の bridge と API token、テンプレート、管理 VM・踏み台 VM。
  - 製品が Worker で扱うもの: 公開名の CNAME、借り手の VM、VM ごとの Firewall の設定。両方から同じものを変更しない。

## 貸出容量とストレージ

- 提供ホストごとに、貸出に使える CPU・メモリ・ディスクを貸し手が割当台帳に登録する。ホスト OS と運用の余裕を除いた値にする。
- 配置先は、借り手の上限とホストの空き容量の両方を満たすホストから、説明しやすい規則で選ぶ（例: 空きメモリが多い順）。
- VM のディスクは各提供ホストのローカルストレージに置く。HDD の用途（VM 用かバックアップ用か）は Q-02・Q-09 で決める。
- 停止した VM や貸出終了後のディスクも、削除するまで容量を使用中として数える。
- 9020 のストレージは未指定のため、貸出容量はそれを確認してから決める。

## VM の払い出し

- 貸し手は、Cloud-Init に対応した Linux テンプレートと VM サイズを用意する（Q-07）。クラスタ化しないので、テンプレートは提供ホストごとに同じ定義で用意する。
- Backend は、検証済みの Ed25519 公開鍵と静的な IP を Cloud-Init で渡す。
- IP は借り手用サブネットの専用範囲から割り当て、DHCP の範囲と重ねない。割当・予備・冷却・解放は割当台帳で追跡する（D-15、D-18）。
- テンプレートの sshd は公開鍵認証だけを受け付け、`PubkeyAcceptedAlgorithms ssh-ed25519` とする。設定はテンプレートの OpenSSH の版で検証する。
- SSH のホスト鍵は VM ごとに生成し、テンプレートに残さない。

### ホスト鍵の受け取り

- テンプレートの `/etc/cloud/cloud.cfg.d/` に、受付口の URL を固定した `phone_home` の設定を置き、`post` は `pub_key_ed25519` と `instance_id` に絞る（D-16）。
- URL は公開名ではなく、管理 VM の管理サービス VLAN の IP を使う。IX の NAT を通ると送信元 IP が変わり、VM を特定できなくなるため。VLAN 間は NAT せずにルーティングする。
- 受付口は、送信元 IP が「初回起動待ち」の VM に割り当てた IP のときだけ、1回だけ受け付ける。送信元 IP は Proxmox Firewall の `ipfilter` で詐称できない。
- 受け取れなかった VM の扱い（接続を止めるか、警告付きで許すか）と再送の手段は Q-21。
- [cloud-init の Phone Home](https://docs.cloud-init.io/en/latest/reference/modules.html)。Proxmox の upload API は `iso`・`vztmpl`・`import` だけを受け付け、VM ごとの snippet は置けない。

## 公開入口と HTTPS

- 外部から到達できるのは、Caddy の 80/443 と踏み台の SSH だけにする。IPv6 では何も公開しない（D-21）。
- 53番は公開しない（D-03）。
- Caddy は登録された名前ごとに、HTTP-01 または TLS-ALPN-01 で証明書を取得する。どちらも外部から 80 または 443 に届く必要がある。[Caddy の自動 HTTPS](https://caddyserver.com/docs/automatic-https)。
- Caddy は既定で Let's Encrypt の他に ZeroSSL も発行元に使う。発行元の固定と CAA は Q-22。
- 証明書の発行は Certificate Transparency のログで公開されるため、公開名は外部から見える前提で扱う。
- 検証で公開と解除を繰り返すときは、発行数の上限に当たらないよう ACME の staging 環境を使う。
- ワイルドカード証明書は使わない。
- LAN 内から公開名を使う通信は、IX で有効になっている NAPT のヘアピンで届く。内部 DNS は置かない（設計の提案）。

### 既存のサービスへの転送

D-25 により、`iaas.tukushityann.net` の配下ではない既存のサービスの名前も Caddy が受け、TLS を終端して 10.98.38.3 へ転送する。以下は設計の提案。

- 転送する名前と転送先は、起動設定に組で明示する。Worker は Caddy の設定を生成するとき、管理 UI と借り手の公開に加えて毎回この組を含める。
- 一覧にない名前を既存のサービスへ流す既定の転送先は置かない。どの経路にも一致しない名前は Caddy が拒否する。
- 既存のサービスの名前は `iaas.tukushityann.net` の配下に置けない。Backend の予約名と重ならないことを起動時に検査する。
- 既存のサービスには送信元として Caddy の IP が見え、利用者の IP は `X-Forwarded-For` で渡る。[Caddy の reverse_proxy](https://caddyserver.com/docs/caddyfile/directives/reverse_proxy)。
- 名前の一覧はリポジトリに書かない。
- 80/443 の転送先を切り替えた直後は、Caddy が既存のサービスの名前の証明書を取得するまで、そのサービスに HTTPS で接続できない。切り替えは利用の少ない時間に行う。

## Route 53

### ゾーンの変更（構築時に貸し手が行う）

| 対象 | 操作 | 理由 |
| --- | --- | --- |
| `iaas.tukushityann.net` の NS | 削除 | 自宅への委任が残っていると、`iaas` 以下を Route 53 が応答しない（F-17） |
| ゾーンの SOA | TTL と minimum を下げる（Q-17） | 否定応答のキャッシュが最大24時間になり、公開直後の名前が引けないことがある |
| `iaas.tukushityann.net` の A | 追加 | 頂点の A への alias（D-20） |
| `jump.iaas.tukushityann.net` の A | 追加 | 頂点の A への alias |

- 頂点の A、メール関係などの既存のレコードは変更しない。
- AAAA は置かない（D-21）。

### Worker の権限

- Worker 専用の IAM の主体を作り、認証情報は管理 VM の Worker だけが持つ。
- `route53:ChangeResourceRecordSets` は、次の3つの条件キーを `ForAllValues:StringLike` などで組み合わせて絞る。[Route 53 の IAM 条件](https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/specifying-rrset-conditions.html)。
  - `route53:ChangeResourceRecordSetsNormalizedRecordNames`: `*.iaas.tukushityann.net`
  - `route53:ChangeResourceRecordSetsRecordTypes`: `CNAME`
  - `route53:ChangeResourceRecordSetsActions`: `CREATE`、`DELETE`
- 他に、反映の確認用の `route53:GetChange` と、照合用の `route53:ListResourceRecordSets` を許可する。
- IAM の `*` はドットを含む複数ラベルにも一致する。1ラベルであること、ワイルドカード（`\052`）でないこと、予約名でないことは Backend が検証する。

```json
{
  "Effect": "Allow",
  "Action": "route53:ChangeResourceRecordSets",
  "Resource": "arn:aws:route53:::hostedzone/<ゾーン ID>",
  "Condition": {
    "ForAllValues:StringLike": {
      "route53:ChangeResourceRecordSetsNormalizedRecordNames": ["*.iaas.tukushityann.net"]
    },
    "ForAllValues:StringEquals": {
      "route53:ChangeResourceRecordSetsRecordTypes": ["CNAME"],
      "route53:ChangeResourceRecordSetsActions": ["CREATE", "DELETE"]
    }
  }
}
```

## 保存と復旧

| 対象 | 保持するもの |
| --- | --- |
| 管理 DB | 借り手、貸出、割当台帳、SSH 公開鍵、提供ホスト、VM とホスト鍵、公開名、公開設定、処理履歴 |
| Caddy | 証明書・秘密鍵・ACME アカウント。設定は管理 DB から再生成できる |
| 踏み台 | 構築設定、SSH ホスト鍵、照会専用入口の認証情報。借り手の鍵と許可は持たない |
| 構築設定と秘密情報 | 起動設定、Proxmox の API token、OIDC のクライアント情報、Worker の AWS 認証情報 |
| 借り手の VM | 仮想ディスクのバックアップ。管理 DB とは別に行う（Q-09） |

- SQLite はオンラインバックアップなど、整合性を保てる方法で保存する。保存先・頻度・保存期間は Q-09。
- 復旧では、管理 DB を戻してから、Proxmox・Caddy・Route 53 の状態を照合して再照合を始める。
- Caddy は API で反映した設定を保存し、再起動時はそこから起動できる（`--resume`）。[Caddy の起動方式](https://caddyserver.com/docs/running#using-the-api)。
  - 管理 DB から再生成できるので、保存した設定に頼らない構成でもよい。

## 停止の影響

| 停止するもの | 影響 |
| --- | --- |
| 管理ホスト | 管理画面、Web 公開、踏み台経由の SSH、既存のサービスへの転送が止まる。借り手の VM は動き続ける |
| 管理 VM だけ | 管理画面、Web 公開、既存のサービスへの転送が止まる。踏み台は照会できないため新規の SSH 認証を拒否する |
| 提供ホスト | そのホスト上の VM が止まる |
| Route 53 の変更 API | 新しい公開と解除が DNS の段階で止まる。既存の名前解決は続く |
| 自宅回線・IX3315 | すべての外部接続が止まる |

公開 IPv4 が変わると、既存 DDNS が更新して TTL が切れるまで、接続できない時間が生じる。
初期版はこの可用性で始める。冗長化は停止の要因ごとに、必要になってから検討する。
