# ネットワーク構成

更新日: 2026-10-15 / 状態: 設計たたき台

基盤管理、個人用の環境、借り手の VM を分け、必要な通信だけを許可する。
VLAN、通信制御、Proxmox Firewall、踏み台はこの資料を正本とする。
既存の機器と LAN は F-18〜F-23 による。機器への変更は行っていない。

## 既存の環境

- 自宅 LAN は VLAN を使わず、IX3315 の bridge-group 1 にまとめた 192.168.10.0/23 で、セカンダリに 172.16.0.0/22 がある（F-21）。
- 10.98.38.0/24 は別拠点と EtherIP over IPsec でつないだ L2 で、80/443 の転送先の 10.98.38.3 もここにある（F-19）。自宅 LAN も EtherIP で別拠点と L2 でつながる。
- IX に IPv4 のパケットフィルタはない。新しいサブインタフェースは、有効にした時点で自宅 LAN と別拠点の両方へルーティングされる。
- 管理ホストは IX の GE1 につながり、既存の個人用 VM は VLAN 非対応の vmbr0 にいる（F-18）。

PeppeSteak の構築では、bridge-group 1、BVI1、BVI10、WAN 側の既存の設定と、管理ホストの vmbr0 を変更しない。

## 機器の役割

IX3315 への直接の収容は D-27。ポートごとの設定は設計の提案。

| 機器 | 役割 |
| --- | --- |
| IX3315 | WAN、ポート転送、借り手 VM の IPv4 NAT、VLAN 間のルーティングと通信制御。GE3 と GE5 で PeppeSteak の VLAN を直接収容する |
| 管理ホストの X710-DA4 | 1ポートを IX の GE3 につなぎ、管理サービスと踏み台の VLAN を通す |
| 提供ホストの 1Gbps NIC | IX の GE5（SW-HUB）につなぎ、基盤管理と借り手の VLAN を通す |
| Proxmox Firewall | 借り手の VM ごとの細かい通信制御と、IP の詐称防止 |
| Catalyst 3850、IX2215×2 | 初期構成では使わない。IX のポートが足りなくなったときや検証環境に使う（Q-14） |

VLAN 間の経路を IX3315 だけに集約し、設計した通信制御を必ず通るようにする。

```mermaid
flowchart TD
    Internet[Internet] --> IX[IX3315]
    IX -->|GE1 / 既存の自宅 LAN| Management[管理ホスト]
    IX -->|GE3 / VLAN 20, 30| Management
    IX -->|GE5 / VLAN 10, 100| Host1[提供ホスト1 / 9020]
    IX -->|GE5 / VLAN 10, 100| Host2[提供ホスト2 / 3070]
    Management --> Control[管理 VM]
    Management --> Bastion[踏み台 VM]
    Management --> Personal[既存の個人用 VM]
    Host1 --> VM1[借り手の VM]
    Host2 --> VM2[借り手の VM]
```

- **GE3:** bridge-group 1 から外し、`encapsulation dot1q` のサブインタフェース（`.20`、`.30`）を置く。マニュアルにあるのは、ルーティングする `.0` とタグ付きの `.N` を同じポートで使う例だけなので、ブリッジに入っている `.0` とタグ付きの `.N` は同じポートで併用しない。
- **GE3 と X710 の接続:** IX は EEPROM が SR か LR のモジュールしか認識しない（F-23）。両端を 10G-SR とマルチモードの光ファイバにするか、EEPROM が SR の 10GBASE-T モジュールと Cat6A にする。X710 がそのモジュールを認識するかは `ethtool -m` で確かめる。リンクできなければ、GE5 の空きポートに 1Gbps でつなぐ。
- **GE5:** port VLAN（`vlan-group`）を設定せず、8ポートを1つの L2 として使い、サブインタフェース（`.10`、`.100`）を置く。提供ホスト間の VLAN 100 の通信は SW-HUB の中で折り返す。未使用のポートは物理的に空けておく。タグ VLAN は MAC アドレスの学習表を共有する。
- **管理ホスト（D-32）:** X710 の1ポートに、VLAN 20・30 だけを通す VLAN 対応の bridge（`bridge-vids 20 30`）を新しく作り、ホスト自身の IP は持たせない。管理 VM、フルリゾルバの VM、踏み台 VM はこの bridge だけにつなぎ、vmbr0 の NIC を持たせない。反映（`ifreload -a`）は、物理コンソールか自宅 LAN から復旧できる状態で行う。
- **提供ホスト:** VLAN 対応の bridge に `bridge-vids 10 100` を付け、管理用の IP を VLAN 10 のインタフェース（例: `vmbr0.10`）に置く。インストーラでは VLAN を指定できないため、インストール後にコンソールで設定する。[Proxmox のネットワーク設定](https://pve.proxmox.com/wiki/Network_Configuration)。
- **帯域:** VLAN 間の通信はすべて IX の CPU を通り、SW-HUB への送信は既定で全体 1Gbps に制限される（IX 機能説明書 §5.5.7）。初期版の通信量ではこの構成で足りる。

## VLAN とサブネット

D-26。PeppeSteak の VLAN は 10.187.0.0/16 の中に置き、IX のフィルタと Proxmox Firewall の「内部宛て」を少ない規則で書けるようにする。
第3オクテットを VLAN ID と揃える。

| 区分 | VLAN | サブネット | 主なアドレス | 含むもの |
| --- | --- | --- | --- | --- |
| 基盤管理 | 10 | 10.187.10.0/24 | .1 IX、.11 提供ホスト1、.12 提供ホスト2 | 提供ホストの Proxmox の管理口 |
| 管理サービス | 20 | 10.187.20.0/24 | .1 IX、.10 管理 VM | 管理 VM（Caddy、Backend） |
| 踏み台 | 30 | 10.187.30.0/24 | .1 IX、.22 踏み台 VM（D-28） | 踏み台 VM |
| 借り手 | 100 | 10.187.100.0/24 | .1 IX、.2〜.9 予約、.10〜.250 を割当台帳で払い出す | すべての借り手の VM（D-07） |
| 自宅 LAN | 既存 | 192.168.10.0/23 | | 管理ホストと IX の管理口、個人用 VM、貸し手の端末 |

- 10.187 は、名前「青椒肉絲」の SHA3-512 から導いた値（`10.{SHA3-512 を整数にした値 % 254 + 1}.0.0/16`）。既存の LAN、別拠点、VPN の利用者の範囲と、VM の中で使われやすい次の範囲のどれとも重ならない。
  - Docker: 172.17〜31.0.0/16、192.168.0.0/16
  - Podman: 10.88.0.0/16
  - k3s: 10.42.0.0/16、10.43.0.0/16
  - Kubernetes: 10.96.0.0/12、10.244.0.0/16
  - Tailscale: 100.64.0.0/10
- 借り手の範囲は、拡張用に 10.187.101.0〜10.187.103.0 を空けておく（設計の提案）。
- 借り手の VLAN には DHCP を置かない。IP は Cloud-Init で静的に渡す。
- 管理 VM の IP は `phone_home` の URL としてテンプレートに入るため、変えるとテンプレートを作り直す必要がある。
- 管理ホストと IX の管理口は自宅 LAN に残す。提供ホストの管理口だけを VLAN 10 に置き、管理 VM から許可する宛先をプレフィックスで区別できるようにする。

借り手の VM は全員が同じ VLAN とサブネットに入る。借り手どうしの分離は Proxmox Firewall で行う。
提供ホストは借り手 VLAN に IP を持たない。借り手の VM から、ホストへ L2 で直接届かないようにするため。

## 通信制御

| 通信 | 許可する範囲 | 制御する場所 |
| --- | --- | --- |
| 外部 → 管理 VM | TCP 80/443（IPv4） | IX |
| 外部 → 踏み台 | TCP 187 を踏み台の TCP 22 へ転送（IPv4、D-28） | IX |
| 自宅 LAN → 基盤管理・管理 VM・踏み台 | 192.168.10.0/23 から、提供ホストの TCP 8006・22、管理 VM と踏み台の TCP 22（D-29） | IX |
| 管理 VM → 提供ホスト | Proxmox API（TCP 8006） | IX、提供ホストの Firewall |
| 管理 VM → 管理ホストの管理口・個人用 VM | 拒否。管理 VM はインターネットに公開しているため | IX、管理ホストの Firewall |
| 管理 VM → Route 53・IdP など | HTTPS（TCP 443） | IX |
| 管理 VM → 借り手 VM | 登録したアプリのポートだけ | IX、VM の Firewall |
| 管理 VM → 既存のサービス（10.98.38.3） | TCP 80/443 だけ（D-25） | IX |
| 踏み台 → 管理 VM | 照会専用入口だけ | IX、管理 VM の Firewall |
| 踏み台 → 借り手 VM | TCP 22 だけ。借り手ごとの宛先の制限は踏み台の sshd で行う | IX、VM の Firewall |
| 借り手 VM → 管理 VM | ホスト鍵の受付口だけ（D-16） | IX、VM の Firewall、管理 VM の Firewall |
| 借り手 VM → インターネット | IPv4 NAT。SMTP(25) は拒否（D-12） | IX、VM の Firewall |
| 借り手 VM → フルリゾルバ | UDP/TCP 53 だけ（D-30、配置は Q-25） | IX、VM の Firewall |
| 借り手 VM → 内部ネットワーク | 拒否。上の例外と、時刻源への通信（Q-24）を除く | IX、VM の Firewall |
| 借り手 VM → 他の借り手 VM | 拒否。同じ借り手の VM 間は Q-11 | VM の Firewall |
| 踏み台 → その他の内部 | 拒否 | IX |
| 別拠点 ⇔ PeppeSteak の VLAN | 拒否。上の既存のサービスへの転送を除く | IX |

- IX のフィルタは D-33 の方式で付ける。
  - PeppeSteak のサブインタフェースの in と out にだけ付け、既存の BVI1・BVI10・WAN 側は変えない。どれにも一致しない通信は捨てられる（IX 機能説明書 §2.30.1）。
  - VLAN の中から始めた通信の戻りは、ダイナミックフィルタで通す（§2.30.2.2）。外から始めることを許す通信（踏み台から VM の 22 など）は out のスタティックフィルタで許可し、その戻りは in の TCP `established` で通す。
  - in では送信元を各 VLAN のサブネットに限り、詐称した送信元を IX でも捨てる。
  - インターネット側からの ICMP（経路 MTU の通知など）はダイナミックフィルタの戻りに当たらないため、サブインタフェースに `ip tcp adjust-mss auto` を設定する。
  - 投入は、running-config の保存、アクセスリストの作成、`shutdown` のままのサブインタフェースへのフィルタの設定、GE3.0 の bridge-group 1 からの除外、`no shutdown` と確認、`write memory` の順に行う。戻すときはサブインタフェースを `shutdown` する。
  - 構築時に実機で確かめること: GE5.0 を `shutdown` のままサブインタフェースが動くか、GE2.1 の NAPT が新しい VLAN の通信も変換するか、同じ方向に並べたスタティックとダイナミックのフィルタがシーケンス順に評価されるか。
- 外部から届くのは、管理 VM の 80/443 と踏み台の SSH の転送だけ。踏み台の外部ポートは TCP 187（D-28）。
- LAN 内から公開名を使う通信は、IX で有効になっている NAPT のヘアピンで管理 VM へ届く。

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
- **送信**: 内部ネットワーク宛てと TCP 25 を拒否し、それ以外を許可する。例外として、管理 VM のホスト鍵の受付口への HTTP と、フルリゾルバへの DNS を許可する。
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

- IX: 手元の IX2000/IX3000 機能説明書 10.11-1.1 の §1 のハードウェア仕様、§2.7「VLAN の設定」（p113〜119）、§2.19「NAT/NAPT の設定」（p264）、§2.20.8「ND プロキシの設定」（p293〜295）、§2.30「パケットフィルタの設定」、§5.5「IX3315 の注意事項」。コマンドリファレンス 10.11 の `ia-pd subscriber`（p243）。実機は 10.11.18（F-20）。
- Proxmox: [ネットワーク](https://pve.proxmox.com/wiki/Network_Configuration)、[Firewall](https://pve.proxmox.com/wiki/Firewall)。
- X710-DA4: [Intel の仕様](https://www.intel.com/content/www/us/en/products/sku/83965/intel-ethernet-converged-network-adapter-x710da4/specifications.html)。4ポートの SFP+、PCIe 3.0 x8。
