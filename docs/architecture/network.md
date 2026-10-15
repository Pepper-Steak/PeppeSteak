# ネットワーク構成案

更新日: 2026-10-15 / 状態: 設計たたき台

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
| 踏み台 → 管理VM | 鍵照会・切断対象の取得に使う照会専用入口だけ。認証付きとし、他の内部APIへは接続させない。ポートは未決 |
| Caddy → 借り手VM | 登録したアプリケーションのポート |
| 各VM → DDNS更新専用入口 | 認証付きAAAA更新だけを許可。PowerDNS管理APIと他の内部APIは引き続き拒否 |
| 借り手 → 他の借り手・基盤・個人用環境 | 既定で拒否 |
| 踏み台 → 基盤・管理サービス内部API・個人用環境 | 既定で拒否。照会専用入口だけを例外とする |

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

共有の踏み台IPをネットワーク側で許可するだけでは借り手を区別できないため、SSH側の借り手別制限も必要とする。

### 照会型の接続許可

2026-10-15に設計判断として採用した。実機では未検証。

鍵と転送先の許可は管理DBだけに保持し、踏み台へ複製しない。
踏み台のsshdは認証のたびに `AuthorizedKeysCommand` で管理VMの照会専用入口へ問い合わせ、その時点の貸出状態から許可を判定する。
踏み台は判定結果を強制するだけにし、借り手ごとのアカウント・公開鍵・転送先リストのファイルを持たない。
借り手の追加、VMの増減、貸出終了のたびに踏み台の設定を書き換えたり、sshdを再読み込みしたりしない。

- 踏み台のOSアカウントは借り手共通の1つとする。名前は未決。借り手はOSアカウントではなく、提示されたEd25519公開鍵のfingerprintで識別する。
- sshdは `AuthorizedKeysCommand <照会コマンド> %u %f` で、提示された鍵のfingerprintを照会コマンドへ渡す。照会コマンドは専用の権限なしユーザーで実行する。
- 照会専用入口は、有効な借り手の登録済みfingerprintに対して1行だけ返す。未登録・削除済みの鍵、貸出終了の借り手、許可先がない場合は何も返さない。鍵の一覧は取得できない形にする。
- 返す行は `restrict,port-forwarding,permitopen="<内部IP>:22" ssh-ed25519 <公開鍵>` の形とする。`permitopen` は借り手に割り当てたVMの数だけ並べ、現在の貸出状態とInstance・IPAllocationから生成する。
- `permitopen` はパターン照合も名前解決も行わない。接続案内ではVMの内部IPを宛先に指定させる。
- 共通アカウントのMatchブロックでは `AllowTcpForwarding local`、`PermitListen none`、`MaxSessions 0`、`PermitTTY no`、`PubkeyAcceptedAlgorithms ssh-ed25519` を設定する。`restrict` だけではセッションを禁止できないため、`MaxSessions 0` でシェル・任意コマンド・SFTPを禁止する。
- agent・X11・Unix-domain socketの転送、VPNトンネルなど、貸出VMへのSSHに不要な機能は許可しない。
- 管理VMの停止中や照会の失敗時は、踏み台への新規認証を拒否する。管理ホストの停止で踏み台経由のSSHも止まる前提は、[インフラ構成](infrastructure.md)の停止を受け入れる範囲と同じ。

照会コマンドの実装、照会専用入口の認証方式（mTLSなど）、照会の上限時間は未決。
これらは借り手用アカウントの制限案であり、貸し手の保守経路は別に設計する。
OpenSSHの対応版で設定を検証し、別の借り手の宛先・任意ポート・シェルの拒否を実機で確認する。
[OpenSSH sshd_config](https://man.openbsd.org/sshd_config#AuthorizedKeysCommand)、[authorized_keysの鍵オプション](https://man.openbsd.org/sshd#AUTHORIZED_KEYS_FILE_FORMAT)。

借り手を束ねるグループを将来導入する場合も、所属関係は管理DBで表し、照会結果に所属先のVMを含める。踏み台の設定は変えない。グループの導入自体は未決。

### 既存転送の切断

照会型でも、確立済みのSSH接続は許可の変更だけでは終了しない。
貸出終了やVM削除時は、踏み台上で対象VMの内部IP:22へ接続しているsshdのプロセスを終了し、対象への接続が残っていないことを確認する。
対象は転送先の接続から特定するため、共通アカウントでもfingerprintとプロセスの対応付けは不要。
同じSSH接続で他のVMへ転送していた場合もその接続ごと終了し、再接続時に改めて照会する。
切断の実行と結果の報告は、踏み台上の常駐処理が照会専用入口から切断対象を取得して行う案とする。通信の向きは踏み台 → 管理VMに揃える。具体的な方式は未決。
公開鍵の削除だけで既存接続が終了したとは扱わず、対象VMの停止・隔離と合わせて切断を確認する。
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

次に、既存配線・サブネット・VLAN、WAN方式と外部ポート到達性、踏み台への到達方法と照会専用入口・既存転送の切断の方式、Catalystの型番・モジュール、X710の装着先を決める。
この段階では機器への接続・設定変更は行っていない。
