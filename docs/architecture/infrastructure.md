# インフラ構成案

更新日: 2026-10-05 / 状態: 設計たたき台

全体の前提・構成図・未決事項は[アーキテクチャ全体](architecture.md)を参照する。
ここでは初期構成を小さく始める配置案と、DNS・HTTPS公開の成立条件を整理する。

## 初期の配置案

```text
自宅ルータ / Firewall
├─ UDP・TCP 53 → platform-vm / PowerDNS
├─ TCP 80・443 → platform-vm / Caddy
└─ 管理LAN / VPN
   ├─ Proxmox管理インターフェース
   └─ platform-vmの管理画面

Proxmox VE
├─ platform-vm（管理者が事前構築）
│  ├─ 管理UI + Backend API + Worker
│  ├─ 管理DB（SQLite候補）
│  ├─ PowerDNS Authoritative + 専用SQLite DB
│  └─ Caddy + 設定・証明書の永続領域
└─ 利用者VM群
   └─ 各VM内のWebアプリケーション
```

初期は管理サービス用VM 1台に集約する案。Proxmoxノード数や既存クラスタ構成は未確認で、単一ノードに限定しない。
platform-vmはPeppeSteak自身の払い出し対象から外し、Proxmoxの管理手段を独立して残す。
サービスの起動方式はsystemdまたはComposeなどから選び、構築時に具体化する。

PowerDNS APIとCaddy Admin APIはVM内のloopbackにbindし、同じVMのBackend/Workerから呼ぶ。
利用者のアプリケーションはplatform-vmに配置せず、別のVMに置く。

## ネットワークの役割

| 役割 | 含むもの | 接続の方針 |
| --- | --- | --- |
| 管理 | Proxmox管理IP、platform-vmの管理IP、管理者端末/VPN | UI/APIとProxmox APIへのアクセスを制限 |
| 公開入口 | platform-vmのDNS・HTTP(S)待受 | 外部から53/80/443を許可 |
| 利用者VM | VMの内部IPとアプリケーション | Caddyからアプリのポートへ接続。利用者のSSHは管理LAN/VPN経由 |

これらは論理上の区分。実際に使うbridge、VLAN、サブネットとFirewallルールは現環境に合わせて決める。
VMネットワークからProxmox管理IPやplatform-vmの管理口へ自由に接続できる構成を避ける。
管理画面をCaddy経由で提供する場合も、管理用listenerとFirewallで管理LAN/VPNに限定し、public listener経由の到達を遮断する。

## DNSの責任分担

親ゾーンは既存DNS事業者が持ち、子ゾーン `iaas.tukushityann.net` を自宅のPowerDNSへ委任する。
PowerDNSには子ゾーンを作り、SOAと子ゾーン側のNSも設定する。
親子のNSを一致させる。[RFC 1034のゾーン管理](https://www.rfc-editor.org/rfc/rfc1034.html#section-4.2.2)。

```dns
; 親ゾーン tukushityann.net（既存DNS事業者）
tukushityann.net.       IN A     <自宅の公開IPv4 / DDNS更新>
; IPv6で到達可能な場合のみAAAAも設定
iaas.tukushityann.net.  IN NS    tukushityann.net.

; 子ゾーン iaas.tukushityann.net（PowerDNS）
iaas.tukushityann.net.        IN SOA   <運用時に設定>
iaas.tukushityann.net.        IN NS    tukushityann.net.
app01.iaas.tukushityann.net.  IN CNAME tukushityann.net.
app02.iaas.tukushityann.net.  IN CNAME tukushityann.net.
```

この例はレコードの役割を示すもので、そのまま投入する設定ではない。
既存のNS名 `tukushityann.net` は維持する前提案。NSの参照先はA/AAAAを持つ名前にし、CNAMEにはしない。
将来 `ns1.tukushityann.net` を専用にする場合は、DDNSと親子のNSをまとめて変更する。
上記のNS名は委任される子ゾーンの外にあるため、名前解決に必要なA/AAAAは親ゾーン側で維持する。

Web名を `tukushityann.net` へのCNAMEにすると、公開IPの変更はDDNS側に集約できる。
ゾーン頂点 `iaas.tukushityann.net` はSOA/NSを持つためCNAMEにせず、公開に使うならA/AAAA更新などを設計する。
[CNAMEと他のデータの関係](https://www.rfc-editor.org/rfc/rfc1034.html#section-3.6.2)。

公開DNSの役割はCaddyへ到達すること。VMの内部IPはBackendの管理データとCaddyの転送設定に保持する。
LAN内で同じ公開URLを利用する方法は、NAT loopbackまたは内部DNSの上書きから選ぶ。内部DNSを使う場合もWeb名は内部のCaddyを指す。

## 外部公開の成立条件

- 自宅の公開アドレスからPowerDNSへUDP/TCP 53が到達する。
- 自宅の公開アドレスからCaddyへTCP 80/443が到達する。
- Caddyから利用者VMの内部IPとアプリケーションのポートへ到達する。
- AAAAを公開する場合は、IPv6側でも該当サービスへの経路とFirewallが成立する。
- ルータや既存サービスが必要なポートを占有していない。

DNSのTCP対応も含めて確認する。[RFC 7766](https://www.rfc-editor.org/rfc/rfc7766.html)。
回線のNAT方式やポート制限で直接公開が成立しない場合は、外部DNSや外部入口を利用する構成へ見直す。
DDNSはアドレスの追従を担当し、ポートの到達性は別に検証する。

## HTTPSの構成案

初期はEndpointごとにドメインをCaddyへ登録し、標準の自動HTTPSを利用する。
HTTP-01は外部の80、TLS-ALPN-01は外部の443への到達が必要。
証明書取得は非同期なので、DNS解決と設定の反映後にHTTPS応答を確認する。
[Caddy Automatic HTTPS](https://caddyserver.com/docs/automatic-https)。

ワイルドカード証明書を使う場合はDNS-01とDNS更新の連携を別途設計する。
PowerDNS用のCaddy DNS provider moduleの選定・組み込みは未検証で、初期構成の前提にしない。
公開経路を外す際は、DNSキャッシュが残っていても元のVMへ転送しない設定にする。

## VM払い出しの構成案

管理者がCloud-Init対応のLinuxテンプレート、VMサイズ、利用可能なstorageとbridgeを用意する。
Backendはその範囲内でVMを作り、SSH公開鍵とネットワーク設定を渡す。
[Proxmox Cloud-Init文書](https://github.com/proxmox/pve-docs/blob/master/qm-cloud-init.adoc)。

内部IPは専用の払い出し範囲から予約する静的割当案とする。
既存VM・DHCPの範囲と重複しないことを確認し、割当と解放を管理DBで追跡する。
動的割当にする場合は、アドレスの検出とCaddy設定の追従方法を追加設計する。

## 保存と復旧

| 保存対象 | 保持するもの |
| --- | --- |
| 管理DB | 所有者、VMID、IP予約、Endpoint、Operation |
| PowerDNS専用DB | ゾーン・レコード。DNSSECを導入する場合は鍵も対象 |
| Caddy | 証明書・秘密鍵・ACMEアカウント、保存された設定 |
| 構築設定と認証情報 | 起動設定、Proxmox/DNSの認証情報、復旧に必要な秘密情報 |
| 利用者VM | 仮想ディスクのバックアップ。管理DBの復元とは別に実施 |

CaddyのAPI更新後の設定を保持し、再起動時は保存済み設定から起動する。
API運用では `--resume` を利用する起動方式が公式に示されている。
[Caddyの起動方式](https://caddyserver.com/docs/running#using-the-api)。

バックアップ先・頻度・保存期間は未決。SQLiteはオンラインバックアップなど整合性を保つ方法を採用する。
復旧時は外部製品の状態を確認してから再照合を開始し、DNS・Caddyの共通設定と管理対象Endpointを復元する。

## 停止を受け入れる範囲

初期配置ではplatform-vmの停止がDNSとWeb入口の停止につながる。
同じProxmoxノードに配置した場合は、そのノードの故障も共通の停止要因になる。
DDNS更新とDNSキャッシュの時間差により、公開IP変更後に接続が不安定になる時間もありうる。
この可用性で開始する案とし、必要になった段階で外部セカンダリDNS、サービスVMの分割、VM基盤のHAを検討する。
DNSだけを冗長化しても自宅回線・Caddy・アプリの停止は解消しないため、停止要因ごとに設計する。
