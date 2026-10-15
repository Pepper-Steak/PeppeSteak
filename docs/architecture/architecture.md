# アーキテクチャ全体

更新日: 2026-10-15 / 状態: 設計たたき台

## 設計の基準

PeppeSteakは、自身の計算資源を他人へ容易かつセキュアに貸し出すためのプロダクト。
学生のチーム開発カリキュラムとして作成し、初期の借り手は信頼できる少人数を想定する。
Proxmox VEでVMとして資源を割り当て、貸し手の制御と借り手の使いやすさを両立する。
VMの作成・起動停止と、必要に応じたWebサービスのDNS・HTTPS公開を初期機能とする。
詳しい利用目的と初期スコープは[PRD](../PRD.md)を参照する。

構想の根拠は2026-10-05の会話と[共有会話](https://chatgpt.com/share/6ac32e5e-dc98-83ee-9e17-e14717502566)。
`self hosted IaaS.md` の古い構想から要件・技術選定を引き継いでいない。
以下の構成は提案であり、実環境に構築済みという意味ではない。

## 前提と候補の区別

| 状態 | 項目 | 内容 |
| --- | --- | --- |
| 確認済み | 目的と開発背景 | 自身の計算資源の容易かつセキュアな貸出。経験のある学生5人、約3か月、AIを用いたコーディング |
| 確認済み | 利用者・初期機能 | 少人数、VM作成・起動停止、WebのDNS・HTTPS公開 |
| 確認済み | 実行基盤 | Proxmox VE |
| 確認済み | SSH認証鍵 | 原則Ed25519のみ。初期の登録対象はOpenSSH形式の `ssh-ed25519` |
| 確認済み | 物理ホスト | 管理用i3-8300機1台、VM提供用OptiPlex 9020と3070の2台 |
| 確認済み | ネットワーク機器 | IX3315、IX2215×2、Catalyst 3850（IP Services）、X710-DA4×1、各PCのRJ45 1Gbps NIC×1 |
| 確認済み | 親ゾーンとDNS委任 | Route 53で管理する `tukushityann.net` から、子ゾーン `iaas.tukushityann.net` を自宅の権威DNSへ委任 |
| 確認済み | AとAAAAの更新 | Aは既存DDNSを利用可能。AAAAは各VMからPowerDNSへDDNS更新 |
| 確認済み | Web公開のIPv6入口 | Web公開名のAAAAもCaddyが動く管理VMのIPv6を指す |
| 想定 | DDNSとNS参照先 | 共有会話に沿い、DDNSを持つ `tukushityann.net` をNS参照先とする。実際のレコードは未確認 |
| 確認済み | 権威DNS・AAAA更新先 | PowerDNS。保存backendはgsqlite3を候補とする |
| 確認済み | 公開入口 | Caddy、IPv4・IPv6のWeb公開名はこの入口へ到達させる |
| 提案 | 管理アプリ | UI + Backend API + 永続化した非同期処理 |
| 提案 | 初期配置 | 管理VMにUI/API・DB・DNS・Caddy、提供ホスト2台に利用者VM群 |
| 確認済み | 管理ホストの実行環境 | 個人用として運用中のProxmox上に管理VMを配置。既存の個人用VMは貸出対象外 |
| 確認済み | 提供系の踏み台 | 管理ホスト上にVMとして配置 |
| 提案 | 踏み台の分離と接続 | 管理VMとは別の専用VM。ProxyJumpで接続し、借り手ごとに割当VMのSSHポートだけを許可 |
| 設計判断 | 踏み台の接続許可 | 照会型を2026-10-15に採用、実機未検証。sshdが認証のたびに鍵のfingerprintで管理DBの許可を照会し、踏み台には鍵・許可を複製しない |
| 提案 | 複数ホストの扱い | 提供ホストごとのProxmox APIを管理。クラスタ・HAは初期の必須条件にしない |
| 開発基盤 | アプリの技術 | Go / TypeScriptの雛形とDDDの依存規則を設定。ライブラリとUIフレームワークは未決 |

PowerDNSはゾーンを操作するREST APIと、APIの読み書きに対応するSQLite backendを持つ。
公開DNSの管理とVMごとのAAAA更新先として使い、保存backendの具体的な構成は別途決める。
[PowerDNS HTTP API](https://doc.powerdns.com/authoritative/http-api/index.html)、[gsqlite3](https://doc.powerdns.com/authoritative/backends/generic-sqlite3.html)。

CaddyはAdmin APIで設定を更新でき、自動HTTPSを提供する。
ドメインと転送先を管理アプリから指定し、IPv4・IPv6とも同じWeb公開の経路を通す構成にする。
[Caddy API](https://caddyserver.com/docs/api)、[Automatic HTTPS](https://caddyserver.com/docs/automatic-https)。

## 全体構成案

管理の経路と、公開Webサービスの通信経路を分けて考える。
初期配置ではPowerDNS、Caddy、Backendを管理ホスト上の管理VMに置き、これらの管理APIは内部に閉じる。
管理ホストはVMの配置先候補に登録せず、BackendはVM提供ホスト2台のProxmox APIを操作する。
提供用踏み台は同じ管理ホスト上の別VMに置く。借り手は管理UIと踏み台を利用し、貸出VMへのSSHは踏み台経由とする。
Proxmoxの管理口への接続は貸し手と管理サービスに限定する。

```mermaid
flowchart LR
    Owner[貸し手 / 管理者] -->|管理者の接続経路| UI
    Borrower[借り手] -->|許可された接続経路| UI
    subgraph ManagementHost[管理ホスト / i3-8300の既存Proxmox]
        subgraph Management[管理VM]
            UI[管理UI] --> API[Backend API]
            API --> DB[(管理DB)]
            Worker[Worker / 状態の再照合] <--> DB
            Worker -->|内部API| PDNS[PowerDNS Authoritative]
            Worker -->|内部API| Caddy[Caddy]
            DDNS[DDNS更新専用入口 / Backend] -->|更新主体と名前の認可| API
        end
        Bastion[提供用踏み台VM / OpenSSH]
        Personal[既存の個人用VM / 貸出対象外]
    end
    Bastion -->|鍵と転送先の許可を照会 / 照会専用入口| API
    Worker -->|管理ネットワーク / API| PVE1[Proxmox / OptiPlex 9020]
    Worker -->|管理ネットワーク / API| PVE2[Proxmox / OptiPlex 3070]
    PVE1 --> VM1[利用者VM群]
    PVE2 --> VM2[利用者VM群]
    Borrower -->|Ed25519認証 / ProxyJump| Bastion
    Bastion -->|借り手ごとの許可先 / SSH| VM1
    Bastion -->|借り手ごとの許可先 / SSH| VM2

    Resolver[外部DNSリゾルバ] --> Parent[Route 53 / tukushityann.net]
    Parent -.->|iaas.tukushityann.net を委任| PDNS
    Resolver -->|UDP / TCP 53| PDNS
    Browser[外部ブラウザ] -->|HTTPS / 公開IP| Caddy
    Caddy -->|内部IPと許可ポート| VM1
    Caddy -->|内部IPと許可ポート| VM2
    VM1 -.->|自分のAAAA更新のみ / 構成案| DDNS
    VM2 -.->|自分のAAAA更新のみ / 構成案| DDNS
    Bastion -.->|踏み台のAAAA更新| DDNS
```

親ゾーン `tukushityann.net` はRoute 53で管理し、子ゾーン `iaas.tukushityann.net` の権威応答は自宅側で行う。
管理UI/APIと踏み台は許可されたLAN・VPNから利用する案。踏み台のインターネットへの直接公開は未決とする。
借り手の接続範囲を管理UI・踏み台と、踏み台経由の自分のVMに限定する。
物理機器の仕様と配置は[インフラ構成](infrastructure.md)、VLANと通信経路の案は[ネットワーク構成](network.md)を参照する。

## 貸出の境界

貸し手は物理資源と基盤を管理し、借り手は割り当てられたVM内で作業する。
VMを利用できることと、ホスト・自宅LAN・他の借り手の資源を管理できることを別の権限として扱う。

初期版に含める要件案は次のとおり。

- VM・Endpoint・操作履歴の閲覧と変更に、借り手単位の認可を適用する。
- 借り手の端末・VMから、他の借り手と基盤管理・保護対象の自宅LANへの通信を制限する。
- 借り手ごとの割当上限と提供ホストの容量を、作成中の予約も含めて管理する。
- Proxmoxなどの基盤認証情報を、借り手のブラウザとVMへ渡さない。
- 登録するSSH公開鍵を解析してEd25519であることを確認し、秘密鍵は借り手の端末で保持する。
- 踏み台は借り手を識別して転送先を制限し、借り手のシェル・任意コマンド実行を許可しない。
- 貸し手が貸出を終了でき、解除後の処理再試行でも接続・公開が復活しないようにする。
- 貸出終了後のデータ保持と削除を区別し、次の借り手に前のディスクや鍵を引き継がない。

具体的な認証方式・VPN・Firewall・資源制限の実装は未決で、要件を実機で検証する。
Ed25519の制限は登録するSSH認証鍵、踏み台の借り手認証、貸出VMの初期SSH設定に適用する。TLS・VPN・DNSSECの鍵は用途ごとに別途設計する。

## 各部分の責任

| 部分 | 担当すること |
| --- | --- |
| Frontend | 貸し手の割当・回収、借り手のVM操作、状態と進捗の表示 |
| Backend API | 認証・認可、割当先・上限・入力の検証、希望する状態の保存 |
| Worker | Proxmox・接続制御・PowerDNS・Caddyへの反映、結果の確認、再試行 |
| 管理DB | 借り手、提供ホスト、容量予約、VM識別子、IP割当、公開設定、操作履歴 |
| Proxmox | VM・仮想ディスク・仮想NICを実際に管理 |
| 提供用踏み台 | 借り手のSSH認証と、割当VMへの制限されたTCP転送。許可は保持せず認証のたびに照会する。借り手のプログラムは実行しない |
| PowerDNS | 委任された公開ゾーンの権威応答とDNSデータの保存 |
| Caddy | TLS終端、証明書管理、Webリクエストの転送 |
| Route 53 / DDNS | 親ゾーンの管理、自宅の公開アドレスの追従と、子ゾーンへの委任 |
| VMごとのDDNSクライアント | 対象VMのIPv6を検出し、許可されたAAAAの更新を依頼 |
| DDNS更新専用入口（提案） | VMの更新主体・対象名・レコード種別を認可し、内部のPowerDNS APIへ反映 |

Frontendから外部製品の管理APIを直接呼び出さない。
管理DBとPowerDNSのDBは別の保存先にし、DNS変更はPowerDNS APIを通す。

## VMと公開サービスを別のリソースにする

- **Instance**: Proxmox上のVM。割当先の借り手、提供ホスト/node/VMID、サイズ、内部IP、希望・観測状態を管理する。
- **Endpoint**: 公開名と、Instance内のアプリケーションのポートの対応。DNS・経路・TLSの状態を管理する。
- **Operation**: 作成・起動・停止・公開などの処理。進捗、外部タスクID、失敗と再試行の情報を保存する。

1台のVMに複数のEndpointを割り当てられるモデルにする。
資源提供者は物理資源の所有者、Instanceの割当先は借り手として区別する。
VMを作るだけでは公開せず、公開を解除してもVMは残す。
VM停止時は名前と割当を保持し、公開経路を停止する案とする。再起動後はアプリの到達を確認して公開を再開する。

## DNSと転送先の関係

公開Web名はIPv4・IPv6ともCaddyへ到達するアドレスに解決させる。
VMの内部IPはCaddyの転送先として保持する。

```text
公開DNS:  app01.iaas.tukushityann.net. CNAME edge.iaas.tukushityann.net.
IPv4:     edge.iaas.tukushityann.net. A    <自宅の公開IPv4 / 既存DDNSと連携>
IPv6:     edge.iaas.tukushityann.net. AAAA <Caddyの管理VMのIPv6 / VM側DDNS>
転送設定: app01.iaas.tukushityann.net → http://10.10.20.123:8080
```

`edge` は共有のWeb入口名の候補。AとAAAAを持つこの名前へWeb名をCNAMEで向け、更新を集約する案とする。
既存DDNSから子ゾーンのAへ反映する方法は未確認。AAAAはCaddyが動く管理VMから更新し、貸出VM自身のIPv6をWeb名の転送先にはしない。
各VMの名前を設ける場合は、そのVMが自分のAAAAだけを更新する。名前の登録と外部からの接続許可は別の操作として扱う。
同じ名前にCNAMEとAAAAを併置できないため、従来の `CNAME tukushityann.net` にAAAAを追加する構成にはしない。
[RFC 1034のCNAME制約](https://www.rfc-editor.org/rfc/rfc1034.html#section-3.6.2)。
インターネット向けのWeb名にVMの内部IPを返す構成は、今回の公開経路と一致しない。
実際のDNSレコードと外部到達性は[インフラ構成](infrastructure.md)で具体化する。

## 処理の流れ

### VM作成

1. 借り手の権限、割当上限、サイズ、テンプレート、Ed25519のSSH公開鍵を検証する。
2. 管理者が許可した提供ホストから配置先を決め、容量・VMID・内部IPを予約する。
3. InstanceとOperationを保存し、ProxmoxでテンプレートからVMを作成する。
4. ネットワーク隔離とVMのSSH鍵を設定し、完了後にそのVMを踏み台の照会結果の許可先へ含めて、借り手の利用を可能にする。
5. 外部タスクの完了と起動状態を確認して、結果を保存する。

Cloud-Init対応テンプレートを使う案とする。Webアプリの配置は利用者が行う。
[Proxmox Cloud-Init文書](https://github.com/proxmox/pve-docs/blob/master/qm-cloud-init.adoc)。

### Web公開

1. 借り手の権限、公開名の重複、割当VM・ポート、アプリの到達性を検証する。
2. EndpointとOperationを保存し、PowerDNSに公開名を登録する。
3. 名前解決を確認し、Caddyにドメインと転送先を登録する。
4. 証明書と外部HTTPSの到達性をIPv4・IPv6で個別に確認して、利用可能として表示する。

DNS設定・経路設定・TLS準備は別の段階として表示する。Caddy APIの成功だけでHTTPSの完成と判定しない。
証明書取得はバックグラウンドで進むためである。
[Caddyの証明書処理](https://caddyserver.com/docs/automatic-https#errors)。

### 公開解除・VM回収

公開解除はCaddyの経路を先に外し、その後DNSレコードを削除する。
VM削除を提供する場合は、関連Endpointと踏み台の接続許可・既存転送の解除完了後にVMを削除し、最後にIPを解放する。
DNSのキャッシュが残る期間はあるため、IP・公開名の再利用ルールを決める。

貸出終了では、借り手の操作権限・接続と公開を解除し、対象VMを停止・隔離する案とする。
踏み台の新規転送許可を外すだけでなく、対象への既存転送も切断する。残った許可や転送がないことを確認してからIPを再利用する。
解除処理の完了を確認してから、貸出終了として表示する。
データ保持・削除の方針は別途決め、残したディスクは容量使用中として扱う。削除完了前にストレージを解放済みと数えない。

## 失敗時の方針

Proxmox・PowerDNS・Caddyを一括で更新する共通トランザクションは持たない構成とする。
各段階の結果を保存し、希望する状態と実際の状態を照合して未完了の段階を再実行する。

タイムアウト時は外部側の結果を確認してから再試行する。
例えばVM作成済みでDNS登録に失敗しても、VMを重複作成したり自動削除したりせず、失敗箇所を表示する。
Caddy設定の変更はWorkerで直列化し、管理画面を含む共通設定を保持する。

## 未決事項と決める順番

| 優先 | 未決事項 | 決定に必要な情報 |
| --- | --- | --- |
| 1 | 実機の配置と貸出容量 | 管理VM・踏み台VMのOSとサイズ、9020のストレージ、HDDの接続先・容量、既存VM、運用用の予約 |
| 1 | 外部公開の成立条件 | IPv4/IPv6、NAT・回線制約、53/80/443到達性、既存サービスのポート使用 |
| 1 | DDNSの具体化 | 既存DDNSから子ゾーンAへの連携、VMごとのAAAA更新認証、IPv6アドレス選択、TTLと更新失敗時の扱い |
| 1 | VMネットワークと接続 | bridge/VLAN、IP範囲、踏み台への到達経路、照会専用入口の認証、既存転送の切断方式、利用者間・管理基盤・自宅LANへの制限 |
| 2 | 利用者と認証 | 既存IdPの有無、ローカル認証またはOIDC、管理者権限 |
| 2 | テンプレートとサイズ | Linuxイメージ、Cloud-Init、SSH接続、容量上限 |
| 2 | 実装技術 | Backend言語、Frontendフレームワーク、管理DB |
| 2 | 復旧とバックアップ | 保存先、頻度、許容する停止時間・データ損失 |
| 2 | 貸出終了とデータ処置 | 利用停止・回収の権限、保持期間、削除と資源再利用の条件 |
| 2 | カリキュラムの範囲 | 5人・約3か月の工程、担当者の割当、評価方法 |
| 3 | 拡張 | LXC、専用NS名、外部セカンダリDNS、クラスタ・HA |

まず1台の提供ホストで、認証・割当・VM作成・SSH接続・貸出終了までの流れを完成させる。
次にWeb公開と2台目の提供ホストへの配置を接続する実装順を提案する。
初期版の目標は提示された実環境での貸出とWeb公開であり、検証順と提供範囲を混同しない。
[チーム開発の進め方](../development-plan.md)を参照する。
