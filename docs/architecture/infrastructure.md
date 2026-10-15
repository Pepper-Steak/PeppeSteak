# インフラ構成

更新日: 2026-10-15 / 状態: 設計たたき台

実機の配置、公開入口、HTTPS、保存と復旧、停止の影響を扱う。
機器の仕様は [前提と決定の記録](../decisions.md) の F-05〜F-08、通信制御は [ネットワーク構成](network.md) を参照する。

## 配置

```text
IX3315（ルータ）
├─ IPv4 TCP 80/443         → 管理 VM / Caddy
├─ IPv4 TCP <SSH 外部ポート> → 踏み台 VM / TCP 22
└─ IPv6 TCP 80/443         → 管理 VM / Caddy

管理ホスト（i3-8300 / 32GB / SSD 512GB / 既存の Proxmox）
├─ 既存の個人用 VM（対象外）
├─ 管理 VM（新設）
│  ├─ Caddy
│  ├─ 管理 UI + Backend API + Worker + 照会専用入口
│  ├─ 管理 DB（SQLite）
│  └─ edge AAAA 更新処理
└─ 踏み台 VM（新設）
   └─ OpenSSH

提供ホスト1（OptiPlex 9020 / i7-4770K / 32GB）→ Proxmox VE → 借り手の VM
提供ホスト2（OptiPlex 3070 / i5-9500T / 32GB / SSD 256GB）→ Proxmox VE → 借り手の VM
```

- 管理 VM と踏み台 VM は貸し手が作る。PeppeSteak は管理ホストの VM を操作せず、管理ホストの Proxmox 認証情報も持たない。
- 管理 VM・踏み台 VM の OS とサイズは Q-02。
- 提供ホストは Proxmox API を個別に登録する。クラスタ化は前提にしない。
- 管理 DB は SQLite で始める。Caddy の Admin API は管理 VM の loopback だけで待ち受ける。
- 外部ポートと公開名は Q-04。

## 貸出容量とストレージ

- 提供ホストごとに、貸出に使える CPU・メモリ・ディスクを貸し手が登録する。ホスト OS と運用の余裕を除いた値にする。
- 配置先は、借り手の上限とホストの空き容量の両方を満たすホストから、説明しやすい規則で選ぶ（例: 空きメモリが多い順）。
- VM のディスクは各提供ホストのローカルストレージに置く。HDD の用途（VM 用かバックアップ用か）は Q-02・Q-09 で決める。
- 停止した VM や貸出終了後のディスクも、削除するまで容量を使用中として数える。
- 9020 のストレージは未指定のため、貸出容量はそれを確認してから決める。

## VM の払い出し

- 貸し手は、Cloud-Init に対応した Linux テンプレートと VM サイズを用意する（Q-07）。
- Backend は、検証済みの Ed25519 公開鍵と静的な IP を Cloud-Init で渡す。
- IP は借り手用サブネットの専用範囲から割り当て、DHCP の範囲と重ねない。割当・冷却・解放は管理 DB で追跡する。
- テンプレートの sshd は公開鍵認証だけを受け付け、`PubkeyAcceptedAlgorithms ssh-ed25519` とする。設定はテンプレートの OpenSSH の版で検証する。
- SSH のホスト鍵は VM ごとに生成し、テンプレートに残さない。

## 公開入口と HTTPS

- 外部から到達できるのは、Caddy の 80/443 と踏み台の SSH だけにする。
- 53番は公開しない（D-03）。
- Caddy は登録された名前ごとに、HTTP-01 または TLS-ALPN-01 で証明書を取得する。どちらも外部から 80 または 443 に届く必要があり、IPv6 の AAAA を出すなら IPv6 でも届く必要がある。[Caddy の自動 HTTPS](https://caddyserver.com/docs/automatic-https)。
- 証明書の発行は Certificate Transparency のログで公開されるため、公開名は外部から見える前提で扱う。
- 検証で公開と解除を繰り返すときは、発行数の上限に当たらないよう ACME の staging 環境を使う。
- ワイルドカード証明書は使わない。使う場合は DNS-01 と Route 53 の連携を別に設計する。
- LAN 内から公開名を使う方法（IX の NAT ループバックか、内部 DNS か）は Q-03 と合わせて決める。

## edge AAAA の更新

- 管理 VM 上の更新処理が、管理 VM の IPv6 の GUA を検出し、変わったときだけ Route 53 の `edge` の AAAA を更新する（Q-12）。
- link-local・ULA・一時アドレスは登録しない。
- 更新に使う IAM の権限は、条件キーで対象を `edge.iaas.tukushityann.net` の AAAA だけに絞る。対象は `route53:ChangeResourceRecordSetsNormalizedRecordNames` と `route53:ChangeResourceRecordSetsRecordTypes`。[Route 53 の IAM 条件](https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/specifying-rrset-conditions.html)。
- AWS の認証情報は管理 VM のこの処理だけが持ち、Backend にも借り手にも渡さない。
- ゾーン頂点の A は既存 DDNS のまま変更しない（D-05）。

## 保存と復旧

| 対象 | 保持するもの |
| --- | --- |
| 管理 DB | 借り手、貸出、SSH 公開鍵、提供ホスト、容量予約、VM、IP 割当、公開設定、処理履歴 |
| Caddy | 証明書・秘密鍵・ACME アカウント。設定は管理 DB から再生成できる |
| 踏み台 | 構築設定、SSH ホスト鍵、照会専用入口の認証情報。借り手の鍵と許可は持たない |
| 構築設定と秘密情報 | 起動設定、Proxmox の API token、OIDC のクライアント情報、AWS の認証情報 |
| 借り手の VM | 仮想ディスクのバックアップ。管理 DB とは別に行う（Q-09） |

- SQLite はオンラインバックアップなど、整合性を保てる方法で保存する。保存先・頻度・保存期間は Q-09。
- IPv6 の到達性は、上流の方式（Q-15）が決まってから設計する。
- 復旧では、管理 DB を戻してから、Proxmox と Caddy の状態を照合して再照合を始める。
- Caddy は API で反映した設定を保存し、再起動時はそこから起動できる（`--resume`）。[Caddy の起動方式](https://caddyserver.com/docs/running#using-the-api)。
  - 管理 DB から再生成できるので、保存した設定に頼らない構成でもよい。

## 停止の影響

| 停止するもの | 影響 |
| --- | --- |
| 管理ホスト | 管理画面、Web 公開、踏み台経由の SSH が止まる。借り手の VM は動き続ける |
| 管理 VM だけ | 上に加えて、踏み台は照会できないため新規の SSH 認証を拒否する |
| 提供ホスト | そのホスト上の VM が止まる |
| 自宅回線・IX3315 | すべての外部接続が止まる |

公開 IPv4 が変わると、既存 DDNS が更新して TTL が切れるまで、接続できない時間が生じる。
初期版はこの可用性で始める。冗長化は停止の要因ごとに、必要になってから検討する。
