# ネットワーク構成

更新日: 2026-10-15 / 状態: 設計たたき台

基盤管理、個人用の環境、借り手の VM を分け、必要な通信だけを許可する。
VLAN、通信制御、Proxmox Firewall、踏み台はこの資料を正本とする。
現在の配線と機器の設定は未確認で、機器への変更は行っていない。

## 機器の役割

| 機器 | 役割 |
| --- | --- |
| IX3315 | WAN、ポート転送、借り手 VM の IPv4 NAT、VLAN 間のルーティングと粗い通信制御 |
| Catalyst 3850 | 各 PC と IX の収容、VLAN trunk。VLAN 間のルーティングは行わない |
| 各 PC の 1Gbps NIC | 必要な VLAN を1本の trunk で収容する |
| Proxmox Firewall | 借り手の VM ごとの細かい通信制御と、IP の詐称防止 |
| IX2215×2、X710-DA4 | 初期構成では使わない（Q-13、Q-14） |

VLAN 間の経路を IX3315 だけに集約し、設計した通信制御を必ず通るようにする。

```mermaid
flowchart TD
    Internet[Internet] --> IX[IX3315]
    IX -->|VLAN trunk| Switch[Catalyst 3850]
    Switch -->|trunk| Management[管理ホスト]
    Switch -->|trunk| Host1[提供ホスト1 / 9020]
    Switch -->|trunk| Host2[提供ホスト2 / 3070]
    Management --> Control[管理 VM]
    Management --> Bastion[踏み台 VM]
    Management --> Personal[既存の個人用 VM]
    Host1 --> VM1[借り手の VM]
    Host2 --> VM2[借り手の VM]
```

## VLAN

ID とサブネットは説明用の例で、既存の構成に合わせて決める（Q-03）。

| 区分 | ID の例 | 含むもの |
| --- | --- | --- |
| 基盤管理 | 10 | Proxmox・IX・Catalyst の管理口、貸し手の管理端末 |
| 管理サービス | 20 | 管理 VM（Caddy、Backend） |
| 踏み台 | 30 | 踏み台 VM |
| 借り手 | 100 | すべての借り手の VM（D-07） |
| 個人用・自宅 LAN | 既存 | 個人用 VM、自宅の端末 |

借り手の VM は全員が同じ VLAN とサブネットに入る。借り手どうしの分離は Proxmox Firewall で行う。
提供ホストは借り手 VLAN に IP を持たない。借り手の VM から、ホストへ L2 で直接届かないようにするため。

## 通信制御

| 通信 | 許可する範囲 | 制御する場所 |
| --- | --- | --- |
| 外部 → 管理 VM | TCP 80/443（IPv4） | IX |
| 外部 → 踏み台 | SSH の外部ポート（IPv4） | IX |
| 貸し手 → 基盤管理 | 管理端末から管理口へ | IX |
| 管理 VM → 提供ホスト | Proxmox API（TCP 8006） | IX、提供ホストの Firewall |
| 管理 VM → 管理ホストの管理口・個人用 VM | 拒否。管理 VM はインターネットに公開しているため | IX、管理ホストの Firewall |
| 管理 VM → Route 53・IdP など | HTTPS（TCP 443） | IX |
| 管理 VM → 借り手 VM | 登録したアプリのポートだけ | IX、VM の Firewall |
| 踏み台 → 管理 VM | 照会専用入口だけ | IX、管理 VM の Firewall |
| 踏み台 → 借り手 VM | TCP 22 だけ。借り手ごとの宛先の制限は踏み台の sshd で行う | IX、VM の Firewall |
| 借り手 VM → 管理 VM | ホスト鍵の受付口だけ（D-16） | IX、VM の Firewall、管理 VM の Firewall |
| 借り手 VM → インターネット | IPv4 NAT。SMTP(25) は拒否（D-12） | IX、VM の Firewall |
| 借り手 VM → 内部ネットワーク | 拒否。ゲートウェイと DNS など必要最小限を除く | IX、VM の Firewall |
| 借り手 VM → 他の借り手 VM | 拒否。同じ借り手の VM 間は Q-11 | VM の Firewall |
| 踏み台 → その他の内部 | 拒否 | IX |

戻りの通信、DNS の参照先、ゲートウェイの扱いは、設定を具体化するときに実機で試験する。

### IPv6

初期版は IPv6 で何も公開しない（D-21）。

- 上流から受け取る IPv6 は /64 が1つで（F-16）、既存の自宅 LAN が使っている。管理サービス・踏み台・借り手の VLAN には IPv6 の prefix を割り当てず、RA も出さない。
- IX の IPv6 フィルタでは、外部からこれらの VLAN への通信を拒否する。既存の自宅 LAN の IPv6 の扱いは変えない。
- 借り手の VM どうしで、IPv6 のリンクローカルによる通信が Proxmox Firewall で遮断されることを実機で確認する。
- IX の NAT/NAPT は IPv4 専用で、ND プロキシは1つのインタフェースにしか設定できない。将来 IPv6 で公開する方式は Q-15。

## Proxmox Firewall

VM の NIC ごとに Firewall を有効にし、Worker が VM の作成・公開・終了に合わせて設定を変える。

- **詐称の防止**: VM の `ipfilter` を有効にし、`ipfilter-net0` の IP set に割り当てた IP だけを登録する。登録した IP 以外を送信元とする通信は破棄される。VM では、この IP set へのアドレス登録が明示的に必要になる。
- **受信**: 踏み台からの TCP 22 と、Caddy から登録したポートへの通信だけを許可する。その他は拒否する。
- **送信**: 内部ネットワーク宛てと TCP 25 を拒否し、それ以外を許可する。例外として、管理 VM のホスト鍵の受付口への HTTP を許可する。
- **RA**: VM の Firewall の `radv`（RA の送信を許可）を無効のままにし、借り手の VM が偽の RA を出せないようにする。
- **貸出終了**: 踏み台からの TCP 22 の許可を外す。

注意点:

- データセンター単位で Firewall を有効にすると、ホスト自体への通信も既定で遮断される。
  - 管理口を締め出さないよう、事前に `management` の IP set を用意してから有効にする。
  - 有効化は SSH 接続を開いた状態で行う。
- 同じ bridge 上の VM 間の通信、2台のホストをまたぐ通信、IP を書き換えた VM からの通信が遮断されることを実機で確認する。

[Proxmox Firewall](https://pve.proxmox.com/wiki/Firewall)。

## 踏み台

借り手の端末から OpenSSH の ProxyJump で踏み台を経由し、自分の VM へ接続する。
踏み台と VM の認証は、どちらも借り手の端末で行う。秘密鍵を踏み台に置かず、agent forwarding も使わない。
[ProxyJump](https://man.openbsd.org/ssh_config#ProxyJump)。

### 照会型の接続許可

照会型の接続許可は D-02 で決定済みで、実機では未検証。

- 踏み台の OS アカウントは借り手共通の1つとする。借り手は、提示された Ed25519 公開鍵の fingerprint で識別する。
- sshd は `AuthorizedKeysCommand <照会コマンド> %u %f` で、提示された鍵の fingerprint を照会コマンドへ渡す。照会コマンドは、専用の権限なしユーザーで実行する。
- 照会専用入口は、有効な貸出を持つ借り手の登録済み fingerprint にだけ、次の1行を返す。

  ```text
  restrict,port-forwarding,permitopen="<VM1 の IP>:22",permitopen="<VM2 の IP>:22" ssh-ed25519 <公開鍵>
  ```

- 未登録の鍵、終了処理中または終了した貸出、接続できる VM がない場合は何も返さない。鍵の一覧は取得できない形にする。
- `permitopen` は名前解決もパターン照合もしない。接続案内では宛先に VM の IP を使わせる。
- 共通アカウントの `Match` ブロックの設定:
  - `AllowTcpForwarding local`
  - `PermitListen none`
  - `PermitTTY no`
  - `MaxSessions 0`
  - `PubkeyAcceptedAlgorithms ssh-ed25519`
  - `AuthenticationMethods publickey`
- `MaxSessions 0` で、シェル・コマンド実行・SFTP を禁止したまま転送だけを許可する。
- 照会できないとき（管理 VM の停止中など）は、何も返らないので新規の認証は失敗する。
- 照会専用入口の認証方式と、照会の上限時間は Q-05。
- 照会の正本は管理 DB だけにする。借り手の追加・VM の増減・貸出終了のたびに、踏み台の設定を書き換えたり sshd を再読み込みしたりしない。

[sshd_config](https://man.openbsd.org/sshd_config#AuthorizedKeysCommand)、[authorized_keys の鍵オプション](https://man.openbsd.org/sshd#AUTHORIZED_KEYS_FILE_FORMAT)。

### IP の再利用と既存接続

`permitopen` は認証した時点で決まり、その SSH 接続が続く間は有効なまま残る。
sshd には、通信の有無に関係なく接続を打ち切る最大寿命の設定がない。
そのため、借り手は別の VM との通信を続けている限り、削除した VM の IP を指す許可を持ったまま接続を保てる。
この IP が他の借り手に割り当てられると、その VM の 22番に届いてしまう。踏み台からの通信は送信元が同じなので、VM の Firewall では借り手を区別できない。

D-15 では、貸出中に削除された VM の IP をその貸出の予備として保持し、他の借り手へ回さない。
他の借り手に割り当てるのは、貸出が終了し、次の節の手順で接続を閉じた後だけにする。

### 貸出終了時の既存接続

照会で拒否するだけでは、確立済みの接続から終了した貸出の VM へ転送できてしまう。
D-11 では、踏み台に常駐処理を置かずに次の組み合わせで閉じる。

1. 照会を拒否し、新規の認証を止める。
2. VM の Firewall で踏み台からの 22番を外し、VM を停止する。以後、その VM への転送は届かない。
3. 踏み台の sshd で、無通信のチャネルを閉じ（`ChannelTimeout`）、開いたチャネルのない接続を閉じる（`UnusedConnectionTimeout`）。
4. IP は冷却期間を置いてから再割当する。冷却期間は、`ChannelTimeout`、`UnusedConnectionTimeout`、TCP の再送が打ち切られるまでの時間の合計より長くする。

手順 2 で VM を止めて Firewall で破棄すると、踏み台には RST が返らない。そのため転送チャネルは開いたまま残り、実際に閉じるのは手順 3 の `ChannelTimeout` になる。
`ChannelTimeout` は、無操作の借り手のセッションも閉じる。値は利用に支障のない長さにし、クライアント側の keepalive（`ServerAliveInterval`）で延長されるかも確認する。
各タイムアウトの値と冷却期間、利用する OpenSSH の版での動作は、実機で確認する（Q-06）。
停止した VM の IP への転送の開始を繰り返すと、接続が `UnusedConnectionTimeout` に掛からず残る可能性がある。これも Q-06 で試験する。
確認できなかった場合は、踏み台上で対象の接続を切断する処理を再検討する。
この組み合わせは、借り手が信頼できる少人数であることを前提にしている。

## 参照した仕様

- IX: 手元の IX2000/IX3000 機能説明書 10.11-1.1 の §2.7「VLAN の設定」、§2.19「NAT/NAPT の設定」（p264）、§2.20.8「ND プロキシの設定」（p293〜295）、§2.30「パケットフィルタの設定」。コマンドリファレンス 10.11 の `ia-pd subscriber`（p243）。実機のソフトウェア版は未確認。
- Catalyst: [VLAN 間ルーティング](https://www.cisco.com/c/en/us/support/docs/lan-switching/inter-vlan-routing/41260-189.html)。実機の IOS XE の版とポート構成は未確認。
- Proxmox: [ネットワーク](https://pve.proxmox.com/wiki/Network_Configuration)、[Firewall](https://pve.proxmox.com/wiki/Firewall)。
- X710-DA4: [Intel の仕様](https://www.intel.com/content/www/us/en/products/sku/83965/intel-ethernet-converged-network-adapter-x710da4/specifications.html)。4ポートの SFP+、PCIe 3.0 x8。
