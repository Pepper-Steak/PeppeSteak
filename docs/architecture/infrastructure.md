# インフラ構成案

更新日: 2026-10-15 / 状態: 設計たたき台

全体の前提・構成図・未決事項は[アーキテクチャ全体](architecture.md)を参照する。
ここでは提示された実機を前提に、管理と貸出の配置、隔離、DNS・HTTPS公開の成立条件を整理する。

## 提示された実機

| 役割 | 機器 | CPU | メモリ | ストレージ |
| --- | --- | --- | --- | --- |
| 管理ホスト（個人用Proxmoxを運用中） | 機種未指定 | Intel Core i3-8300 | DDR4 32GB | SSD 512GB |
| VM提供ホスト1 | OptiPlex 9020 | Intel Core i7-4770K | DDR3 32GB | 未指定 |
| VM提供ホスト2 | OptiPlex 3070 | Intel Core i5-9500T | DDR4 32GB | SSD 256GB |
| 追加ストレージ | HDD多数 | — | — | 台数・容量・接続先未確認 |

機器仕様はユーザー提供情報。VM提供側の物理メモリは合計64GBで、管理ホストの32GBは貸出容量に含めない。
貸出可能容量はホストOS・既存VM・運用用の余裕を除いて設定し、物理容量をそのまま割当上限にはしない。
9020の起動・VM保存用ディスク、追加HDDの状態と配置、機器間の配線と既存ネットワーク設定は未確認。

| ネットワーク機器 | 台数 | 確認済みの情報 / 役割案 |
| --- | --- | --- |
| NEC IX3315 | 1 | ルータ。WAN接続・公開入口・VLAN間通信の制御を担当する案 |
| NEC IX2215 | 2 | 利用可能。検証環境・予備などの用途候補 |
| Cisco Catalyst 3850 | 1 | IP Services。ホスト接続とVLAN trunkを担当する案 |
| Intel X710-DA4 | 1枚 | 利用可能。装着先と対向ポート・ケーブルは未決 |
| 各PCのNIC | 各1 | RealtekまたはIntelのRJ45 1Gbps |

初期の接続は各PCの1Gbps NICとCatalystのVLAN trunkを基本案とする。
NICの追加・高速化は、X710の装着先と対向設備を確認して決める。
具体的な役割と隔離の案は[ネットワーク構成](network.md)を参照する。

## 初期の配置案

```text
IX3315 / 自宅ルータ・通信制御
├─ UDP・TCP 53 → 管理ホスト / PowerDNS
├─ TCP 80・443 → 管理ホスト / Caddy
├─ 管理者の接続経路 → 管理UIとProxmox管理口
└─ 借り手の接続経路 → 管理UIと提供用踏み台 → 自分のVMのみ

管理ホスト（i3-8300 / 32GB / SSD 512GB）
├─ 既存の個人用VM（貸出対象外）
├─ 管理VM（追加予定）
│  ├─ 管理UI + Backend API + Worker
│  ├─ 管理DB（SQLite候補）
│  ├─ PowerDNS Authoritative + 専用SQLite DB
│  └─ Caddy + 設定・証明書の永続領域
└─ 提供用踏み台VM（追加予定 / 管理VMと分離）
   └─ OpenSSH / 借り手の認証と割当VMへの転送先制限（許可は管理VMへ照会）

VM提供ホスト1（OptiPlex 9020 / i7-4770K / 32GB）
└─ Proxmox VE → 借り手ごとのVM

VM提供ホスト2（OptiPlex 3070 / i5-9500T / 32GB / SSD 256GB）
└─ Proxmox VE → 借り手ごとのVM

追加HDD群 → VM保存・バックアップ等の用途と接続先は未決
```

管理サービスは既存の個人用Proxmox上に作る管理VMへ集約する案。
提供系の踏み台を管理ホスト上のVMとして提供することは確認済み。管理VMとは別VMに分ける案とする。
管理VMと踏み台VMのOS・サイズ・保存先は既存の個人用VMの使用量を確認して決める。
管理ホスト・管理VM・踏み台VM・個人用VMは貸出用の計算資源から外し、Proxmoxの管理手段を独立して残す。
管理VMと踏み台VMの初期作成は貸し手が行い、PeppeSteakから管理ホストのVMを作成・停止・削除する構成にはしない。
踏み台は借り手の公開鍵と接続許可を持たず、認証のたびに管理VMの照会専用入口へ問い合わせる。管理ホストのProxmox操作権限をこの連携に使わない。
提供ホストは各Proxmox APIを登録して扱い、初期はクラスタ化を必須にしない案とする。既存のOS・クラスタ構成は未確認。
サービスの起動方式はsystemdまたはComposeなどから選び、構築時に具体化する。

PowerDNS APIとCaddy Admin APIは管理VM内のloopbackから呼ぶ構成を基本案とする。
コンテナを分ける場合は、公開ポートを持たない内部接続経路を具体化する。
借り手のプログラムは提供ホスト上のVMに置き、管理ホストには配置しない。
借り手と貸出VMから、既存の個人用VMへの通信も保護対象として制限する。

## 貸出容量とストレージ

提供ホストごとに、使用可能なCPU・メモリ・ストレージと運用用の予約を登録する。
借り手の上限とホストの空き容量の両方を満たす配置先を選び、作成中の予約も容量計算に含める。
初期の配置は管理者が許可したホストを順に選ぶなど、説明しやすいルールから始める案とする。

VMディスクは各提供ホストのローカルストレージを使う案とし、HDDを共通の容量として数える前に接続先・用途を決める。
バックアップ用HDDとVM用HDDの配置、保存先の独立性、使える容量は未決。
初期は分散ストレージや自動マイグレーションを必須にせず、停止したVMのディスクも削除までは容量使用中として扱う。

## ネットワークの役割

| 役割 | 含むもの | 接続の方針 |
| --- | --- | --- |
| 基盤管理 | Proxmox管理IP、管理ホストの管理IP、貸し手の端末/VPN | 貸し手と管理サービスのみ接続可能 |
| 借り手の接続 | 管理UI、提供用踏み台、借り手の端末/VPN、割当VM | 管理UIと踏み台への接続、踏み台経由の自分のVMへのSSHのみ |
| 公開入口 | 管理ホストのDNS・HTTP(S)待受 | 外部から53/80/443を許可 |
| 利用者VM | VMの内部IPとアプリケーション | Caddyから許可ポートへ接続。利用者間の通信は既定で拒否する案 |

これらは論理上の区分。Catalyst 3850のtrunkとProxmoxのVLAN対応bridgeで収容し、IX3315にVLAN間の経路と通信制御を集約する案とする。
VLAN ID、サブネット、既存の個人用ネットワークとの接続とFirewallルールは現環境に合わせて決める。
借り手の端末・VMからProxmox管理IP、管理サービスの内部API、保護対象の自宅LANへの到達を制限する。
VPN接続を許可する場合も、借り手が基盤管理ネットワーク全体へ接続できる設定にはしない。
踏み台は専用VLANに置く案とし、Proxmox管理口・管理サービスの内部API・個人用VMへの経路は許可しない。管理VMの照会専用入口だけを例外とする。
借り手ごとのSSH転送先制限は踏み台で行い、ネットワーク側では踏み台から貸出VMのSSHポートへの通信だけを許可する。
管理画面をCaddy経由で提供する場合は、専用listenerとFirewallで許可経路に限定し、公開Web用listener経由の到達を遮断する。

利用者間の隔離は、VM外のFirewall・ネットワーク側で実施する。借り手が変更できるゲストOS内の設定だけに依存しない。
Proxmox Firewallを使う案では、対象バージョン・方式・NICの適用設定を確認し、同一bridge内とIPv4/IPv6の通信も実機で検証する。
VMごとのFirewall設定とNICへの有効化は公式文書で説明されている。
[Proxmox Firewall文書](https://github.com/proxmox/pve-docs/blob/master/pve-firewall.adoc)。

## DNSの責任分担

親ゾーン `tukushityann.net` はRoute 53で管理し、子ゾーン `iaas.tukushityann.net` を自宅の権威DNSへ委任する。
自宅側のAAAA更新先はPowerDNSとする。保存backendはgsqlite3を候補とする。
PowerDNSには子ゾーンを作り、SOAと子ゾーン側のNSも設定する。
親子のNSを一致させる。[RFC 1034のゾーン管理](https://www.rfc-editor.org/rfc/rfc1034.html#section-4.2.2)。

```dns
; 親ゾーン tukushityann.net（Route 53）
tukushityann.net.       IN A     <自宅の公開IPv4 / 既存DDNS>
iaas.tukushityann.net.  IN NS    tukushityann.net.

; 子ゾーン iaas.tukushityann.net（PowerDNS）
iaas.tukushityann.net.        IN SOA   <運用時に設定>
iaas.tukushityann.net.        IN NS    tukushityann.net.
edge.iaas.tukushityann.net.   IN A     <自宅の公開IPv4 / 既存DDNSと連携>
edge.iaas.tukushityann.net.   IN AAAA  <Caddyが動く管理VMのIPv6 / VM側DDNS>
app01.iaas.tukushityann.net.  IN CNAME edge.iaas.tukushityann.net.
app02.iaas.tukushityann.net.  IN CNAME edge.iaas.tukushityann.net.
; 各VMの名前を設ける場合の例。名前の登録だけでは外部接続を許可しない
jump.iaas.tukushityann.net.   IN AAAA  <踏み台VMのIPv6 / VM側DDNS>
vm01.iaas.tukushityann.net.   IN AAAA  <対象VMのIPv6 / VM側DDNS>
```

この例はレコードの役割を示すもので、そのまま投入する設定ではない。
NS参照先とDDNS対象を `tukushityann.net` とする点は共有会話から引き継いだ想定で、実際のレコードは未確認。
NSの参照先はA/AAAAを持つ名前にし、CNAMEにはしない。
将来 `ns1.tukushityann.net` を専用にする場合は、DDNSと親子のNSをまとめて変更する。
上記のNS名は委任される子ゾーンの外にあるため、そのアドレスは親ゾーン側で維持する。
NS名のAAAAを設ける場合はPowerDNSが動く管理VMへ到達するIPv6にし、Route 53側への更新方法を別途決める。子ゾーンへのDDNS更新では親ゾーンのAAAAは変更されない。

`edge.iaas.tukushityann.net` はCaddyの共有入口名の候補。AとAAAAの更新元を分け、Web名はこの入口へのCNAMEにする案とする。
同じ名前にCNAMEとAAAAを併置できないため、親のDDNS名へのCNAMEにVM固有のAAAAを足す方法は使わない。
ゾーン頂点 `iaas.tukushityann.net` はSOA/NSを持つためCNAMEにせず、公開に使うならA/AAAA更新などを設計する。
[CNAMEと他のデータの関係](https://www.rfc-editor.org/rfc/rfc1034.html#section-3.6.2)。

Web公開名はIPv4・IPv6ともCaddyへ到達させる。各VM固有の名前とWeb公開名を区別し、VMの内部IPはBackendの管理データとCaddyの転送設定に保持する。
LAN内で同じ公開URLを利用する方法は、NAT loopbackまたは内部DNSの上書きから選ぶ。内部DNSを使う場合もWeb名は内部のCaddyを指す。

## AとAAAAのDDNS更新

| 対象 | 更新元 | 反映する値 |
| --- | --- | --- |
| Web入口のA | 既存DDNS | IX3315経由でCaddyへ到達する公開IPv4 |
| Web入口のAAAA | Caddyが動く管理VM | そのVMへ到達するIPv6 |
| 各VMのAAAA | 対象VMのDDNSクライアント | そのVMへ到達するIPv6 |

既存DDNSが子ゾーンのAも更新できる場合は、その処理を利用する。親ゾーンのAだけを更新する場合は、既存DDNSの結果をPowerDNSのWeb入口Aへ反映する連携を追加する。現在の実装は未確認。
IPv6は各VMでアドレスを検出し、起動時・アドレス変更時・定期確認でAAAAを更新する案とする。
更新用の管理VM内の固定経路を用意し、まだ更新されていない公開AAAAに接続しないと更新できない循環を避ける。
公開するIPv6には到達可能なGUAを選び、link-local・ULA・一時アドレス・無効なアドレスを登録しない方針。アドレス取得方法とprefix変更時の処理は実環境に合わせて検証する。

初期の更新経路は「各VMのクライアント → DDNS更新専用入口 → PowerDNS HTTP API」を提案する。
VMごとの資格情報で更新主体を識別し、管理側に登録した名前のAAAAだけを更新させる。PowerDNSの管理API keyはVMへ配布しない。
管理VM・踏み台VMの名前は貸し手が登録し、貸出VMに共通のWeb入口を更新する権限を渡さない。
PowerDNSのHTTP APIは静的API keyで認証するため、名前ごとの制限はDDNS入口側で実施する構成案。
[PowerDNS APIの認証](https://doc.powerdns.com/authoritative/http-api/index.html#authentication)。

直接更新する代案はRFC 2136とVM別TSIG・名前/AAAAの更新policy。TSIGをゾーンに登録するだけでは名前別の制限にならず、Lua policyを使う場合は既存の認可方式が置き換わるため、認証と認可を含めて検証する。
[PowerDNS Dynamic DNS Update](https://doc.powerdns.com/authoritative/dnsupdate.html)。
TTL・再試行間隔・更新停止時のAAAA削除・資格情報の失効は未決。DNS更新だけでIPv6の経路やFirewallが成立したとは判定しない。

## 外部公開の成立条件

- 自宅の公開アドレスからPowerDNSへUDP/TCP 53が到達する。
- 自宅の公開アドレスからCaddyへTCP 80/443が到達する。
- Caddyから利用者VMの内部IPとアプリケーションのポートへ到達する。
- Web入口のAAAAを公開する場合は、Caddyの管理VMまでIPv6で80/443が到達し、正しい証明書で応答する。
- 各VMにGUAとAAAAがあっても、Web・SSHなどの通信許可はVM外のFirewallで制限する。貸出VMのSSHは踏み台経由の方針を維持する。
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
Backendはその範囲内でVMを作り、検証済みのEd25519 SSH公開鍵とネットワーク設定を渡す。
[Proxmox Cloud-Init文書](https://github.com/proxmox/pve-docs/blob/master/qm-cloud-init.adoc)。

踏み台の借り手認証と貸出VMの初期SSH設定はEd25519の公開鍵認証に限定する案とする。
テンプレートのOpenSSH版に合わせて `PubkeyAcceptedAlgorithms ssh-ed25519` などの設定を確認し、他の認証経路も含めて方針どおりに動くことを検証する。
利用者認証鍵とSSHホスト鍵は別に扱い、ホスト鍵はVMごとに生成する。
[OpenSSHの公開鍵認証設定](https://man.openbsd.org/sshd_config#PubkeyAcceptedAlgorithms)。

借り手の端末からProxyJumpで踏み台を経由する案とし、貸出VMの認証も端末で行う。借り手の秘密鍵を踏み台に保存せず、agent forwardingは不要とする。
借り手共通のアカウントと照会型の転送先制限、シェルの禁止、貸出終了時の切断は[ネットワーク構成](network.md)で整理する。
踏み台への入口は許可されたLAN/VPNを初期案とする。直接公開する場合の公開名・外部SSHポート・到達制御は未決で、53/80/443の公開とは別に決める。

内部IPは専用の払い出し範囲から予約する静的割当案とする。
既存VM・DHCPの範囲と重複しないことを確認し、割当と解放を管理DBで追跡する。
動的割当にする場合は、アドレスの検出とCaddy設定の追従方法を追加設計する。

## 保存と復旧

| 保存対象 | 保持するもの |
| --- | --- |
| 管理DB | 借り手・上限、提供ホスト・容量予約、VMID、IP予約、Endpoint、Operation |
| DDNS | 更新主体と許可名、登録したIPv6・反映結果・更新時刻、VMごとの資格情報の失効状態 |
| 踏み台 | 構築設定、SSHホスト鍵、照会専用入口の認証情報。借り手の公開鍵と転送先の許可は管理DBにだけ保持する |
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

初期配置では管理ホストの停止が管理操作、DNS、Web入口、踏み台経由のSSH接続の停止につながる。
踏み台は認証のたびに管理VMへ照会するため、管理VMだけが停止した場合も踏み台への新規接続は拒否される。
VM提供ホストの停止は、そのホスト上のVMの停止につながる。管理ホストと提供ホストを物理的に分けても、自宅回線・ルータなどは共通の停止要因として残る。
DDNS更新とDNSキャッシュの時間差により、公開IP変更後に接続が不安定になる時間もありうる。
この可用性で開始する案とし、必要になった段階で外部セカンダリDNS、サービスVMの分割、VM基盤のHAを検討する。
DNSだけを冗長化しても自宅回線・Caddy・アプリの停止は解消しないため、停止要因ごとに設計する。
