# ネットワーク構成案

更新日: 2026-10-05 / 状態: 設計たたき台

自身の計算資源を他人へ貸すために、基盤管理・個人用環境・借り手のVMを分け、必要な経路だけを許可する。
以下は提示された機器を使う配置案であり、現在の配線や投入済み設定を示すものではない。

## 機器の役割案

| 機器 | 初期の役割案 |
| --- | --- |
| IX3315 | WAN接続、公開用ポートの転送、VLAN間のルーティングと通信制御 |
| Catalyst 3850 / IP Services | PCとIXの収容、VLAN trunk。初期案ではVLAN間の経路をIXへ集約 |
| 各PCのRJ45 1Gbps NIC | 管理・サービス・借り手のVLANを1本のtrunkで収容 |
| IX2215×2 | 別の検証ネットワーク、VPN検証、予備などの用途候補 |
| X710-DA4×1 | 装着先と対向設備の確認後に、追加ポート・高速化用途を決定 |

## 物理接続の基本案

```mermaid
flowchart TD
    Internet[Internet] --> IX[IX3315 / 経路と通信制御]
    IX -->|VLAN trunk| Switch[Catalyst 3850 / IP Services]
    Switch -->|RJ45 1Gbps / VLAN trunk| Management[管理ホスト / 既存Proxmox]
    Switch -->|RJ45 1Gbps / VLAN trunk| Host1[OptiPlex 9020 / Proxmox]
    Switch -->|RJ45 1Gbps / VLAN trunk| Host2[OptiPlex 3070 / Proxmox]
    Management --> Control[管理VM / UI・API・DNS・Caddy]
    Management --> Bastion[提供用踏み台VM / OpenSSH]
    Management --> Personal[既存の個人用VM / 保護対象]
    Host1 --> VM1[借り手のVM群]
    Host2 --> VM2[借り手のVM群]
```

既存の個人用Proxmoxと自宅ネットワークの接続を確認してから、管理ホストのtrunkとbridgeの構成を具体化する。
初期案ではVLAN間ルーティングをIX3315に集約し、Catalystに同じVLAN間の別経路を作らない。
これにより、設計した通信制御を通る経路を明確にする。

## VLANの区分案

以下のIDは説明用の候補。既存のVLAN・IP範囲と重複しない値を選ぶ。

| 区分 | ID例 | 含むもの |
| --- | --- | --- |
| 基盤管理 | 10 | Proxmox・IX・Catalystの管理口、貸し手の管理端末 |
| 管理サービス・公開入口 | 20 | 管理VMのUI/API、PowerDNS、Caddy |
| 提供用踏み台 | 30 | 管理ホスト上の専用踏み台VM。基盤管理とは分離 |
| 借り手A | 101 | Aに割り当てるVM |
| 借り手B | 102 | Bに割り当てるVM |
| 個人用・自宅LAN | 既存構成に合わせる | 個人用VM、自宅端末などの保護対象 |

借り手ごとのVLANを事前に用意し、Backendは許可されたVLANをVMのNICへ割り当てる案とする。
借り手には任意のVLAN IDやtrunkを指定させず、画面には「自分のVMへの接続」として提供する。
同一借り手のVM間で許可する通信と、外向き通信の範囲は別途決める。

## 通信制御の方針

| 通信 | 許可する範囲の案 |
| --- | --- |
| 外部 → 管理VM | PowerDNSのUDP/TCP 53、CaddyのTCP 80/443 |
| 貸し手 → 基盤管理 | 管理者用の接続経路から許可する管理口 |
| 借り手 → 管理VM | 認証付きUI/API。内部の製品管理APIへは接続させない |
| 借り手 → 踏み台 | 許可された接続経路からEd25519の公開鍵認証。貸出VMへの直接SSHは許可しない案 |
| 踏み台 → 借り手VM | 貸出VMのSSHポートのみ。踏み台側で借り手ごとに自分のVMだけを許可 |
| 管理VM → 提供ホスト | Workerに必要なProxmox APIと管理対象の経路 |
| 管理VM → 踏み台 | 鍵・転送先制限の同期に必要な専用の管理経路。方式とポートは未決 |
| Caddy → 借り手VM | 登録したアプリケーションのポート |
| 各VM → DDNS更新専用入口 | 認証付きAAAA更新だけを許可。PowerDNS管理APIと他の内部APIは引き続き拒否 |
| 借り手 → 他の借り手・基盤・個人用環境 | 既定で拒否 |
| 踏み台 → 基盤・管理サービス内部API・個人用環境 | 既定で拒否 |

踏み台への到達は許可されたLAN/VPNを初期案とする。VPNの終端と、踏み台をインターネットへ直接公開するかは未決。
LAN接続でも同じ権限の境界を適用する。
VLANの分離と通信制御を組み合わせ、同じVLAN内のVM通信はProxmox側でも制御する。
管理VMから公開入口と基盤管理の間を自由に中継する経路を作らず、許可する製品API・アプリ接続を限定する。
実際のIPv4/IPv6、戻り通信、DNS、ゲートウェイ、送信元のなりすまし対策は、具体的な設定と実機試験で確認する。

Web公開名のAは既存DDNSの公開IPv4を使い、AAAAはCaddyが動く管理VMのIPv6を使う。両方の通信経路でCaddyを通す。
IPv6の経路・RA/DHCPv6・prefix配布・Firewallを別途具体化し、IPv4のNAT設定だけでIPv6側も制御できたとは扱わない。
各VMのAAAA登録は公開ポートを開ける操作と分け、貸出VMへの直接SSHと保護対象への通信はIPv6でも拒否する。
DDNS入口は専用listenerと認証・対象名の認可を設ける案。貸出VMや踏み台から管理VM全体へ接続を許可する構成にはしない。

## 提供用踏み台のSSH接続案

借り手の端末 → 管理ホスト上の踏み台VM → 割当VMのSSHポート、という経路にする。
OpenSSHのProxyJumpを利用し、踏み台と貸出VMの認証を端末から行う。秘密鍵は端末で保持する。
[OpenSSH ProxyJump](https://man.openbsd.org/ssh_config#ProxyJump)。

初期は借り手ごとに専用のOSアカウントを用意し、管理者が管理する公開鍵と転送先リストを適用する案。
共有の踏み台IPをネットワーク側で許可するだけでは借り手を区別できないため、SSH側の借り手別制限も必要とする。

- 借り手の認証は登録済みEd25519公開鍵に限定する。
- 借り手用設定では `AllowTcpForwarding local` と `PermitOpen` を使い、割当VMの固定内部IPとSSHポートだけを許可する。許可先がない場合は `PermitOpen none` とする。
- `MaxSessions 0` でシェル・任意コマンド・SFTPのセッションを禁止し、ProxyJumpに必要な転送だけを提供する。
- agent・X11・Unix-domain socketの転送、VPNトンネルなど、貸出VMへのSSHに不要な機能は許可しない。

これらは借り手用アカウントの制限案であり、貸し手の保守経路は別に設計する。
OpenSSHの対応版で設定を検証し、別の借り手の宛先・任意ポート・シェルの拒否を実機で確認する。
[OpenSSH sshd_config](https://man.openbsd.org/sshd_config)。

貸出終了やVM削除時は、転送先リスト・認証許可の変更に加えて対象への既存転送を切断する。
公開鍵の削除や設定の再読み込みだけで既存接続が終了したとは扱わず、対象VMの停止・隔離と合わせて切断を確認する。
解除済みの接続許可や転送が残っていないことを確認してから、内部IPを次の割当に再利用する。

## X710-DA4の扱い

IntelのX710-DA4仕様には4ポート、10/1GbE、PCIe 3.0 x8、SFP+の接続が示されている。
装着先PCのスロット・ブラケット、Catalystの正確な型番と搭載モジュール、SFP+/DACを確認して使い方を決める。
10Gbpsの経路は両端の対応を確認して構成する。各PCの既存RJ45接続は1Gbpsを基本として容量と通信量を見積もる。
[Intel X710-DA4仕様](https://www.intel.com/content/www/us/en/products/sku/83965/intel-ethernet-converged-network-adapter-x710da4/specifications.html)。

## 仕様確認と未決事項

- IXは、手元のIX2000/IX3000機能説明書 **10.11-1.1** の§2.7「VLANの設定」（物理p113以降）、§2.30「パケットフィルタの設定」（物理p469以降）を参照した。実機のソフトウェア版は未確認。
- Catalystのtrunk・VLAN間ルーティングの仕様は[Cisco公式文書](https://www.cisco.com/c/en/us/support/docs/lan-switching/inter-vlan-routing/41260-189.html)を参照。実際のIOS XE版とポート構成は未確認。
- Proxmoxのbridge・VLANは[公式ネットワーク文書](https://github.com/proxmox/pve-docs/blob/master/pve-network.adoc)を参照。実際のbridge名と設定は未確認。

次に、既存配線・サブネット・VLAN、WAN方式と外部ポート到達性、踏み台への到達方法と許可の同期方式、Catalystの型番・モジュール、X710の装着先を決める。
この段階では機器への接続・設定変更は行っていない。
