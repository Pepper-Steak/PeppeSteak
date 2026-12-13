# 事実・決定・未決事項の索引

<!-- このファイルは scripts/docs/generate-index.mts が生成します。直接編集しないでください。 -->

事実は対象ごとのファイル、決定は ADR、未決事項は GitHub Issues で管理します。状態の正本は各リンク先です。

## 事実

| ID / 見出し | 対象 | 内容 | 記録 |
| --- | --- | --- | --- |
| F-01 | プロジェクト | 目的は、自身の計算資源を他人へ容易かつセキュアに貸し出すこと | [開く](facts/project.md#f-01) |
| F-02 | プロジェクト | ある程度の開発経験がある学生5人が、約3か月のチーム開発カリキュラムとして作る。Codex Pro・Claude MAX 等を用いたコーディングを前提とする | [開く](facts/project.md#f-02) |
| F-03 | プロジェクト | 利用者は自分と信頼できる少人数 | [開く](facts/project.md#f-03) |
| F-04 | プロジェクト | VM の実行基盤は Proxmox VE | [開く](facts/project.md#f-04) |
| F-06 | 提供ホスト | 提供ホスト1: OptiPlex 9020 / DDR3 32GB / ストレージ未指定。提供ホスト2: OptiPlex 3070 / DDR4 32GB / SSD 256GB。CPU は F-30 | [開く](facts/hosts/provided-hosts.md#f-06) |
| F-07 | ストレージ | 追加の HDD が多数ある。台数・容量・接続先は未確認 | [開く](facts/hosts/storage.md#f-07) |
| F-08 | ネットワーク機器の一覧 | ネットワーク機器: NEC IX3315、IX2215×2、Cisco Catalyst 3850（IP Services）、Intel X710-DA4×1。各 PC に RJ45 1Gbps NIC が1つ。X71… | [開く](facts/network/inventory.md#f-08) |
| F-09 | WAN 回線 | WAN は IPv4 のポート開放ができる方式（PPPoE 等） | [開く](facts/network/wan.md#f-09) |
| F-10 | Route 53 | `tukushityann.net` は Route 53 で管理し、ゾーン頂点の A は既存の DDNS 処理が Route 53 へ更新している | [開く](facts/dns/route53.md#f-10) |
| F-12 | プロジェクト | 提供用の踏み台は管理ホスト上の VM とする | [開く](facts/project.md#f-12) |
| F-13 | プロジェクト | SSH 認証鍵は原則 Ed25519。初期に受け付ける形式は OpenSSH の `ssh-ed25519` | [開く](facts/project.md#f-13) |
| F-14 | プロジェクト | 料金案内のユーモア要素は「利用料金：メンバーに昼飯1回おごり」 | [開く](facts/project.md#f-14) |
| F-16 | IPv6 | IPv6 は DHCPv6-PD で /64 を1つ受け取っている | [開く](facts/network/ipv6.md#f-16) |
| F-17 | Route 53 | Route 53 を読み取って確認: `iaas.tukushityann.net` に `tukushityann.net` への NS 委任が残っている。SOA の TTL と minimum はどちらも 86400 | [開く](facts/dns/route53.md#f-17) |
| F-18 | OptiPlex 8100 | i3-8100 のホストは DDR4 32GB / SSD 512GB で、個人用の Proxmox として運用中。読み取って確認: オンボードの 1Gbps NIC を既存の bridge（vmbr0、VLAN 非対… | [開く](facts/hosts/optiplex-8100.md#f-18) |
| F-19 | IX3315 | IX3315 を読み取って確認: 公開 IPv4 の TCP 80/443 は、別のサービスを動かしている 10.98.38.3 へ転送している | [開く](facts/network/ix3315.md#f-19) |
| F-20 | IX3315 | IX3315 のポート: GE0・GE1 は 1Gbps、GE2 は 10GBASE-T で WAN、GE3 は 10G SFP+（モジュール未装着）、GE4・GE5 は各8ポートの SW-HUB。GE4 は自宅 LA… | [開く](facts/network/ix3315.md#f-20) |
| F-21 | IX3315 | 既存の LAN は VLAN を使わず、IX の bridge-group 1 に GE0・GE1・GE3・GE4 をまとめた 192.168.10.0/23（セカンダリ 172.16.0.0/22）。10.98.38… | [開く](facts/network/ix3315.md#f-21) |
| F-22 | ネットワーク機器の一覧 | Catalyst 3850 は WS-C3850-48P-E、ネットワークモジュールは C3850-NM-4-10G | [開く](facts/network/inventory.md#f-22) |
| F-23 | IX3315 | IX の SFP+ は EEPROM が SR か LR のモジュールだけを認識し、BX・DAC・AOC は使えない。EEPROM が SR の 10GBASE-T モジュールは使った実績がある | [開く](facts/network/ix3315.md#f-23) |
| F-24 | PowerEdge T110 II | PowerEdge T110 II（Xeon E3-1270 v2 / 4コア8スレッド / メモリ 32GB）を借用できる見込み。返却はプロジェクトの終了後で、放置されていた機器のためディスクのデータは消してよい。デ… | [開く](facts/hosts/poweredge-t110-ii.md#f-24) |
| F-25 | OptiPlex 8100 | 既存の個人用 VM は i3-8100 から退ける（他の機器へ移すか畳む）。8100 を PeppeSteak 専用にできる | [開く](facts/hosts/optiplex-8100.md#f-25) |
| F-26 | IX3315 | IX3315 の GE0（1Gbps RJ45）は結線されておらず空いている。bridge-group 1 には所属している（F-21）。GE1 と各ホストの現状の結線は未確認（#38） | [開く](facts/network/ix3315.md#f-26) |
| F-27 | Hyper-V 用 PC | 貸し手が許可: 管理ホストの再起動等のメンテナンス時は、この PC の Hyper-V VM `Hyper-Proxmox` を退避先として使用してよい | [開く](facts/hosts/hyperv-pc.md#f-27) |
| F-28 | Hyper-V 用 PC | この PC を読み取って確認: Windows 11 Pro、i5-14600K、物理メモリ約 64 GiB。物理 NIC は有線 Realtek 2.5GbE が 1Gbps で接続中、Wi-Fi は未接続。有線の予… | [開く](facts/hosts/hyperv-pc.md#f-28) |
| F-29 | Hyper-V 用 PC | Hyper-V を読み取って確認: `Hyper-Proxmox` は停止中、Generation 2、構成バージョン 12.0、10 vCPU、固定メモリ 8 GiB。VHDX は動的拡張で上限 64 GiB。仮想化… | [開く](facts/hosts/hyperv-pc.md#f-29) |
| F-30 | 提供ホスト | 指定の SSH 先で `lscpu` と DMI の機種名を読み取って確認: `ssh proxmox` は `root@10.98.38.2` に解決され、OptiPlex 3070 / i3-9300T / 4コア… | [開く](facts/hosts/provided-hosts.md#f-30) |
| F-31 | 提供ホスト | `root@192.168.11.86` を読み取って確認: i3-8100 / 4コア4スレッド。F-30 の2台とこのホストはすべて物理アドレス幅39ビット、Proxmox VE 9.2.21、`/dev/kvm`… | [開く](facts/hosts/provided-hosts.md#f-31) |
| F-32 | Hyper-V 用 PC | `root@172.17.219.223` へ指定鍵で SSH 接続して読み取り: DMI は Microsoft Corporation / Virtual Machine、`lscpu` は i5-14600K /… | [開く](facts/hosts/hyperv-pc.md#f-32) |
| F-33 | 提供ホスト | `lscpu` の比較で、F-30・F-31 の物理3台すべてに `pclmulqdq`・`pcid`・`invpcid`・`erms`・`xsaveopt`・`fsgsbase`・`smep`・`rdrand`・`r… | [開く](facts/hosts/provided-hosts.md#f-33) |
| F-34 | 提供ホスト | 貸し手の回答: PeppeSteak の機器に UPS はない | [開く](facts/hosts/provided-hosts.md#f-34) |
| F-35 | Route 53 | 権威サーバ（`ns-879.awsdns-45.net`）への問い合わせで確認: 既存 DDNS が更新するゾーン頂点の A の TTL は 300 | [開く](facts/dns/route53.md#f-35) |
| F-36 | 提供ホスト | 貸し手の回答: 提供ホスト3台（9020・3070・8100）のディスクはすべて SSD。9020 の容量は未確認 | [開く](facts/hosts/provided-hosts.md#f-36) |
| VM の一覧・詳細と接続案内 | プロジェクト | PR #55 の API 契約では、VM の一覧・詳細は `lifecycle`、`desiredState`、`observedState` を別々に返す。接続に必要な情報が準備済みで VM のホスト鍵が未受信の場合… | [開く](facts/project.md) |
| VM の変更 API の受付 | プロジェクト | PR #55 の契約では、作成・起動・停止・削除は Operation を返し、鍵の照会設定の変更だけが同期で VM を返す。作成時の SSH 公開鍵は借り手から決まり、依頼者が選択する項目はない。削除後の公開サービス… | [開く](facts/project.md) |
| 認証・利用者管理のユースケース | 認証・利用者管理 API | 2026-11-26、ログアウト、招待受諾、利用者一覧、個人の利用者登録と招待発行、既存利用者への招待発行、外部 ID 解除の Domain・Application・Presentation を実装した。貸し手専用 A… | [開く](facts/identity-api.md) |

## 決定

| ID / ファイル名 | 決定 | 記録 |
| --- | --- | --- |
| D-01 | Backend は Go、Frontend は TypeScript。管理アプリはモジュラーモノリスとし、identity / lending / compute / publication の4コンテキストで DDD… | [ADR](adr/d-01.md) |
| D-02 | 踏み台の接続許可は照会型。sshd の `AuthorizedKeysCommand` が認証のたびに管理 VM へ問い合わせ、踏み台には鍵も許可も置かない | [ADR](adr/d-02.md) |
| D-03 | DNS は Route 53 の `tukushityann.net` ゾーンで完結させる。自宅に権威 DNS を置かない | [ADR](adr/d-03.md) |
| D-07 | 借り手の隔離は、単一の借り手用 VLAN と VM の NIC ごとの Proxmox Firewall で行う。借り手ごとの VLAN は作らない | [ADR](adr/d-07.md) |
| D-08 | 管理 UI は Caddy 経由で、踏み台は SSH でインターネットへ公開する。VPN は使わない | [ADR](adr/d-08.md) |
| D-09 | 管理 UI のログインは外部 IdP に任せ、登録されたアカウントだけを受け付ける。登録は招待（D-58）と、組織への招待なしの参加（D-78、D-80）で行う。パスワード・メール認証・passkey などの認証手段を… | [ADR](adr/d-09.md) |
| D-10 | 貸出は借り手単位とし、割当上限と期限を持つ。借り手は個人（1人の利用者）か組織（D-79）とする。期限の到来または貸し手の操作で終了し、その借り手の VM・公開・接続をすべて回収する。借り手は貸出が終わっても残り、貸し… | [ADR](adr/d-10.md) |
| D-11 | 貸出終了時の既存 SSH 接続は、専用の常駐処理を作らずに閉じる。手段は、照会の拒否、踏み台から VM への通信遮断、VM の停止、IP の冷却期間、sshd のタイムアウトの組み合わせ | [ADR](adr/d-11.md) |
| D-12 | 借り手 VM からインターネットへの IPv4 通信は NAT で許可し、SMTP(25) など悪用されやすい通信と内部ネットワーク宛てを遮断する。内部宛ての例外は D-16 | [ADR](adr/d-12.md) |
| D-14 | lint はルールの無効化とインライン抑制を原則禁止し、コードを直す。コードの性質上避けられない箇所は理由付きで抑制を許す。抑制が多いルールは、ルールごとの無効化を許す | [ADR](adr/d-14.md) |
| D-15 | 貸出中に削除された VM の IP は、その貸出の予備として保持し、他の借り手へ回さない。予備は新しい VM に優先して使い、予備と使用中の IP の合計は貸出の VM 数の上限を超えない。貸出の終了後に冷却期間を置い… | [ADR](adr/d-15.md) |
| D-16 | VM のホスト鍵は、テンプレートに焼き込んだ cloud-init の `phone_home` で初回起動時に管理 VM へ送らせ、借り手に fingerprint を表示する。借り手 VM から管理 VM のこの受… | [ADR](adr/d-16.md) |
| D-17 | 管理 UI は `https://iaas.tukushityann.net` に置き、紹介ページから `/console/` へログインする。セッション cookie は `__Host-` を付け、状態を変える要求… | [ADR](adr/d-17.md) |
| D-18 | 借り手の上限・提供ホストの貸出容量・IP の割当を、lending コンテキストの1つの割当台帳（AllocationLedger）集約で管理する。VMID は予約に含めず、作成時に Proxmox で採番する | [ADR](adr/d-18.md) |
| D-19 | 公開名ごとに Worker が Route 53 へ CNAME を作成し、解除と貸出終了で削除する。ワイルドカードのレコードは置かない | [ADR](adr/d-19.md) |
| D-20 | `iaas.tukushityann.net` の A をゾーン頂点の A への Route 53 alias とする。既存 DDNS は変更しない | [ADR](adr/d-20.md) |
| D-21 | 初期版は IPv4 だけで公開し、AAAA と、その更新処理を置かない。借り手の VM はプライベート IPv4 だけを持つ | [ADR](adr/d-21.md) |
| D-22 | 解除した公開名は、貸出が続く間は元の借り手に保留し、貸出の終了後に冷却期間を置いて解放する。保留中の名前も公開名の数の上限に数える | [ADR](adr/d-22.md) |
| D-23 | 他の人が自分の機器に PeppeSteak を構築できるようにすること（IaC による構築の自動化）は将来の展望とする。初期版の完成条件には含めないが、スコープ外の項目とは区別する | [ADR](adr/d-23.md) |
| D-24 | 構築先には、VLAN、VLAN 間のルーティングと通信制御、IPv4 の NAT とポート転送ができる業務用相当のルータを要件とする。一般家庭向けのルータは対象にしない | [ADR](adr/d-24.md) |
| D-25 | 公開 IPv4 の TCP 80/443 は管理 VM の Caddy へ転送する。10.98.38.3 の既存のサービスは、Caddy が TLS を終端し、名前ごとに 10.98.38.3 へ転送する | [ADR](adr/d-25.md) |
| D-28 | 踏み台は `jump.iaas.tukushityann.net` の TCP 187 で公開し、IX の NAPT で 10.187.30.22 の TCP 22 へ転送する（`ip napt service Pep… | [ADR](adr/d-28.md) |
| D-30 | 借り手の VM と管理基盤の DNS には、PeppeSteak 用に新設するフルリゾルバを使う。自宅 LAN の既存の DNS とは共有しない | [ADR](adr/d-30.md) |
| D-31 | 借り手の VM と管理基盤には、PeppeSteak の内部に置く時刻源を必ず用意する。時刻源は外部の複数のソースに同期させる | [ADR](adr/d-31.md) |
| D-33 | IX の通信制御は、PeppeSteak のサブインタフェースの in と out にだけフィルタを付け、どれにも一致しない通信は拒否する。VLAN の中から始めた通信の戻りはダイナミックフィルタで通し、外から始めるこ… | [ADR](adr/d-33.md) |
| D-34 | 管理 DB は SQLite とし、スキーマ定義とクエリには Ent を使う。Ent の生成型は infrastructure に閉じ込め、集約をまたぐ Edge は張らず ID で参照する。マイグレーションは Ent… | [ADR](adr/d-34.md) |
| D-35 | Ent の型検査に加えて、借り手ごとの認可・予約の競合・再試行の冪等性を application で検証する。Repository は実 SQLite で対象分離・DB 制約・版番号による競合検出を検証する。一時ファイ… | [ADR](adr/d-35.md) |
| D-36 | 管理 DB のトランザクションは短く保ち、DB の競合時は読み直しと業務条件の再検証から再試行する。外部 API は DB トランザクションの外で実行する。複数サーバーでの運用や多数の同時書き込みが必要になった場合は … | [ADR](adr/d-36.md) |
| D-37 | 初期版では、借り手が貸出中に自分の VM を削除できる。VM の作成、一覧・詳細、起動・停止とともに提供する | [ADR](adr/d-37.md) |
| D-38 | 借用する PowerEdge T110 II（F-24）を PeppeSteak 専用の管理ホストとし、管理 VM・踏み台 VM・フルリゾルバの VM・記録用の VM（D-74）を置く。借り手の VM はこのホストに置… | [ADR](adr/d-38.md) |
| D-39 | 既存の個人用 VM を退けた i3-8100（F-25）を提供ホスト3台目とし、初期版の配置対象を提供ホスト3台にする | [ADR](adr/d-39.md) |
| D-40 | PeppeSteak の VLAN は IX3315 に直接収容する。管理ホストはオンボードの 1Gbps NIC を IX の GE0 につなぎ（bridge-group 1 から外す）、VLAN 11・20・30 … | [ADR](adr/d-40.md) |
| D-41 | PeppeSteak の VLAN は 10.187.0.0/16 から VLAN ごとに /24 を割り当て、第3オクテットを VLAN ID と揃える。基盤管理（提供ホスト）10（10.187.10.0/24）、基… | [ADR](adr/d-41.md) |
| D-42 | 提供ホストと管理ホストの Proxmox の管理口（TCP 8006・22）、管理 VM・踏み台 VM・記録用の VM の SSH（TCP 22）へは、自宅 LAN の 192.168.10.0/23 から許可する。セ… | [ADR](adr/d-42.md) |
| D-43 | F-27 の `Hyper-Proxmox` を、管理ホストの計画メンテナンス時の一時退避先として設計に組み込む。管理 VM・踏み台 VM・フルリゾルバの VM を、停止後の Proxmox バックアップから復元して貸… | [ADR](adr/d-43.md) |
| D-44 | 退避中も管理用 VM の IP・公開名・ホスト鍵を維持し、元と退避先で稼働させる VM 一式は常に片方だけにする。切り戻しは退避先を停止して最新のデータを戻す。退避先を貸出容量・自動配置・Proxmox クラスタ・HA… | [ADR](adr/d-44.md) |
| D-45 | VM の CPU 機能は、復元先を含む全対象で QEMU/KVM が公開でき、隔離・時刻同期・復元の条件を満たすものをすべて有効にする。借り手用は提供ホスト3台で x86-64-v3 以上、管理用は T110 II と… | [ADR](adr/d-45.md) |
| D-46 | 借り手の VM の IP は、その VM が Proxmox 上に存在する間は使用中とし、冷却・空きに移さない。貸出の終了後に残した VM（#26）も同じで、冷却期間は貸出の終了と、Worker が確認した VM の削… | [ADR](adr/d-46.md) |
| D-47 | 借り手の VM の電源の状態は、借り手が最後に選んだ状態を維持する。Worker は Instance の希望する状態を Proxmox の `onboot` に写し、電源の操作より先に書き換える（起動は `onboo… | [ADR](adr/d-47.md) |
| D-48 | 停電は全機器の突然の電源断として扱う（F-34）。管理ホストと提供ホストの BIOS は AC 電源の復帰時に電源を入れる。管理ホストでは管理用 VM だけを `onboot=1` とし、フルリゾルバ → 管理 VM … | [ADR](adr/d-48.md) |
| D-49 | 提供ホストに「保守中」の状態を設け、貸し手が切り替える。保守中のホストは新しい VM の配置先にせず、VM の中からの shutdown の判定（D-47）を止める。共有ストレージがないためライブマイグレーションはせず… | [ADR](adr/d-49.md) |
| D-50 | 製品は、外部の監視サービスにも、環境に固有の監視機能（IX のネットワークモニタ、Lambda など）にも依存しない。管理ホストの外から止まったことを知らせる仕組みは製品の範囲外とし、構築先の要件にも入れない。製品は貸… | [ADR](adr/d-50.md) |
| D-51 | Worker は、Caddy が動かしている設定と、管理 DB から生成した設定を30秒ごとに比べ、違っていれば反映し直す | [ADR](adr/d-51.md) |
| D-52 | 管理アプリは、UI のビルド結果とマイグレーションの SQL を埋め込んだ Go の1つのバイナリとして配る。版ごとに `/opt/peppesteak/releases/<版>/` に置いて `/opt/peppes… | [ADR](adr/d-52.md) |
| D-53 | マイグレーションは、Ent のスキーマから golang-migrate の形式で生成してバイナリに埋め込み、起動時に受け付けを始める前に適用する。SQLite のドライバは pure Go の `modernc.or… | [ADR](adr/d-53.md) |
| D-54 | 秘密情報は systemd の credentials に揃え、`/etc/credstore/` に置いた root だけが読めるファイルを `LoadCredential=` で渡す。環境変数・起動設定のファイル・… | [ADR](adr/d-54.md) |
| D-55 | Proxmox の API token には1年の期限を付ける。各秘密情報の期限か次の入れ替え日を起動設定に書き、30日前から要対応（D-50）に出す。入れ替えは貸し手が手で行い、年に1回、運用に関わる人の交代、漏えい… | [ADR](adr/d-55.md) |
| D-56 | Route 53 を操作する AWS の主体は、Worker 専用の IAM ユーザーとアクセスキーとする。権限は条件キーで絞ったまま（[インフラ構成](architecture/infrastructure.md#w… | [ADR](adr/d-56.md) |
| D-57 | 管理 UI のセッションは管理 DB に置き、cookie には CSPRNG で作った識別子と、160 ビット以上の検証子だけを入れる。DB には識別子と検証子の SHA-256 だけを保存し、定数時間で比べる。ログ… | [ADR](adr/d-57.md) |
| D-58 | 利用者の登録は招待で行う（組織への招待なしの参加は D-78・D-80）。招待は、貸し手が個人の借り手へ、貸し手と組織の管理者が招待制の組織へ出す（D-79、D-82）。招待リンクは画面で発行し、発行した人が自分の連絡… | [ADR](adr/d-58.md) |
| D-59 | 認証の手段は、identity の application が定める「外部の認証」の port とし、OIDC はその adapter の1つとする。domain は OIDC を知らず、外部の認証で確かめた外部 ID… | [ADR](adr/d-59.md) |
| D-60 | Worker の Proxmox の API token は、各提供ホストのパスワードを持たない `peppesteak@pve` の、権限を分離した token `peppesteak@pve!worker` とし、… | [ADR](adr/d-60.md) |
| D-61 | Proxmox の API の TLS は、ホストごとの CA（`/etc/pve/pve-root-ca.pem`）だけを信頼の起点にして、Go の標準の検証で確かめる。貸し手は CA を SSH で取り出し、API… | [ADR](adr/d-61.md) |
| D-62 | VM の Firewall の規則は、データセンターの security group や alias を参照せず、Worker が VM ごとにすべて生成して照合する。データセンターとホストの Firewall（有効化… | [ADR](adr/d-62.md) |
| D-63 | データセンターの `next-id` で、提供ホストごとに重ならない VMID の範囲を決める（例: 提供ホスト1は 10000〜19999、2は 20000〜29999、3は 30000〜39999） | [ADR](adr/d-63.md) |
| D-64 | 提供ホストの VM のディスクは、各ホストの SSD の LVM-thin に置く。構築時、VM を置く前に `lvs -S 'lv_attr =~ ^t' -o lv_name,zero` で thin pool の… | [ADR](adr/d-64.md) |
| D-65 | 割当台帳では VM のディスクを仮想的な大きさで数え、割り当て過ぎをしない。貸し手が登録する貸出容量は、thin pool からテンプレート・metadata・余裕を除いた値にする。snapshot は使わない。VM … | [ADR](adr/d-65.md) |
| D-66 | VM のネットワークとディスクの使用量を制限する。NIC の `rate` と、ディスクの `mbps_rd`・`mbps_wr`・`iops_rd`・`iops_wr`（短い上振れは `_max`）を VM サイズに… | [ADR](adr/d-66.md) |
| D-67 | 悪用の苦情から借り手を特定できるようにする。IX の NAPT のアクセスログを compact 形式・`create-only` で記録し、アクセスリストで送信元を借り手の VLAN（10.187.100.0/24）… | [ADR](adr/d-67.md) |
| D-68 | 貸出に「一時停止」の状態を設け、貸し手だけが一時停止・再開できる。一時停止にすると、Worker は公開を Caddy から外し（CNAME と公開名は保持）、踏み台から VM への通信を Firewall で遮断し、… | [ADR](adr/d-68.md) |
| D-69 | IX の NAPT は、内部アドレスごとの上限（`ip napt translation max-entries per-address`）を既定の 65535 のまま、インタフェース全体の上限を IX3315 で設定… | [ADR](adr/d-69.md) |
| D-70 | 開発中にチームが更新する検証環境は、提供ホスト3（8100）に貸し手が pool `peppesteak` の外で作る入れ子の Proxmox の VM に置き、その中に検証用の管理 VM・踏み台・試験用の VM を一… | [ADR](adr/d-70.md) |
| D-71 | 検証環境の VM は VLAN 120（10.187.120.0/24）に置き、本番の VLAN と自宅 LAN へは届かないようにする（フルリゾルバと時刻源への通信を除く）。外からは公開 IPv4 の別のポートで届け… | [ADR](adr/d-71.md) |
| D-72 | 検証環境の管理 UI は `stg.iaas.tukushityann.net:8443`、試験用の公開名は `*.stg.iaas.tukushityann.net` とし、本番では `stg` を予約名にする。検証… | [ADR](adr/d-72.md) |
| D-73 | 記録は、アプリのログ、監査の記録、割当の履歴（D-67）、NAPT のアクセスログ、踏み台の sshd のログに分ける。アプリのログは `log/slog` の JSON を stdout に出して journald … | [ADR](adr/d-73.md) |
| D-74 | 管理ホストに、インターネットに公開しない記録用の VM（10.187.20.40）を置く。IX の NAPT のアクセスログ、管理 VM のアプリのログ、踏み台の sshd のログを syslog で受け取る。記録用の… | [ADR](adr/d-74.md) |
| D-75 | NAPT のアクセスログ、アプリのログ（VM の鍵の照会の記録、D-81 を含む）、踏み台の sshd のログは90日、監査の記録（組織への出入りを含む）と割当の履歴は1年残し、過ぎたら消す。管理 DB の記録は Wo… | [ADR](adr/d-75.md) |
| D-76 | domain は記録しない。application は composition root から注入した `*slog.Logger` を使い、`slog.Default` などのグローバルな状態は使わない。監査の記録は… | [ADR](adr/d-76.md) |
| D-77 | 初期版の IdP は Google と GitHub とする。Google は OIDC で、スコープは `openid` と `profile` だけを要求する。ID Token の `iss` は `https:/… | [ADR](adr/d-77.md) |
| D-78 | 招待制の組織（D-79）では、Google のアカウントの参加を「招待した人だけ」か「Workspace 全体」から選べる。「Workspace 全体」とそのドメインは、貸し手が承認のときに決める。「Workspace… | [ADR](adr/d-78.md) |
| D-79 | 借り手としての組織を設ける。種類は招待制の組織と GitHub の Org 連携の組織（D-80）とし、組織のメンバーは全員でその組織の VM を使う。招待制の組織は、組織を作れる利用者が名前・目的・Google のア… | [ADR](adr/d-79.md) |
| D-80 | GitHub の Org 連携の組織は、その Org の owner が GitHub App をインストールした後、貸し手がインストール先の一覧から作り、貸出を付ける。インストールだけでは何も起きない。Org は数値… | [ADR](adr/d-80.md) |
| D-81 | VM の SSH の鍵は、作成時に Cloud-Init で入れたものに加え、VM の sshd が `AuthorizedKeysCommand` でログインのたびに管理 VM の VM 向けの受付口へ照会する（鍵の… | [ADR](adr/d-81.md) |
| D-82 | 招待制の組織には、メンバーを管理する組織の管理者を1人以上置く。GitHub の Org 連携の組織で GitHub の Org の owner が外で担う役割を、PeppeSteak の中で持つ。組織を申請した人が最… | [ADR](adr/d-82.md) |
| D-83 | 踏み台の照会（D-02）では、照会専用入口が送信元の IP で踏み台 VM を確かめ、踏み台には秘密情報を置かない。照会専用入口は管理サービス VLAN の IP で待ち受け、接続元が起動設定の踏み台の IP のときだ… | [ADR](adr/d-83.md) |
| D-84 | `tukushityann.net` のゾーンの SOA の TTL と minimum、Worker が作る公開名の CNAME の TTL は、既存 DDNS が更新するゾーン頂点の A の TTL（300、F-3… | [ADR](adr/d-84.md) |
| D-85 | 管理用の VM の OS は、管理 VM・フルリゾルバの VM・記録用の VM を Debian 13、踏み台 VM を OpenBSD（8.0）とする。検証環境（D-70）の管理 VM と踏み台も、それぞれ同じ OS… | [ADR](adr/d-85.md) |
| D-86 | 管理用の VM の OS のセキュリティ更新は自動で入れる。Debian 13 の VM は `unattended-upgrades` で Debian のセキュリティ更新だけを毎日入れ、OpenBSD の踏み台 V… | [ADR](adr/d-86.md) |
| D-87 | 管理用の VM のサイズは、管理 VM を 2 vCPU・メモリ 2 GiB・ディスク 16 GiB、踏み台 VM を 1 vCPU・1 GiB・10 GiB、フルリゾルバの VM を 1 vCPU・1 GiB・8 G… | [ADR](adr/d-87.md) |
| D-88 | 8100 に置く検証用の入れ子の Proxmox の VM（D-70）は、2 vCPU・メモリ 8 GiB・ディスク 128 GiB とする。中には、本番（D-87）と同じサイズの検証用の管理 VM と踏み台、テンプレ… | [ADR](adr/d-88.md) |
| D-89 | 提供ホストの貸出容量は、次の規則で貸し手が構築時に測って登録する。CPU はスレッド数の2倍までの vCPU とする。メモリは割り当て過ぎにせず、物理メモリからホスト用の 4 GiB を除く。ディスクは D-65 のと… | [ADR](adr/d-89.md) |
| D-90 | 管理 UI 向け API は REST + JSON とし、`api/openapi.yaml` を正本にする。Go は oapi-codegen の strict server（標準の `net/http`）、Typ… | [ADR](adr/d-90.md) |
| 2026-11-19-lender-management-api | 次を API に加える。 | [ADR](adr/2026-11-19-lender-management-api.md) |
| 2026-11-20-borrower-scoped-api | - 借り手は、種別（`user` か `organization`）と ID の組で表す。貸出の応答と作成の要求は、この組を `borrower` に持つ。 | [ADR](adr/2026-11-20-borrower-scoped-api.md) |
| 2026-11-20-frontend-react-vite | 管理画面は React と Vite で、TSX を使った静的な SPA として作る。型検査はルートの TypeScript 7 の `tsc` で行い、ビルドは Vite で行う。画面の切り替えはブラウザの履歴で行い… | [ADR](adr/2026-11-20-frontend-react-vite.md) |
| 2026-11-20-instance-lifecycle-and-keys | - VM は、作成から削除までの段階（`lifecycle`）と、電源の希望する状態・観測した状態を別々に持つ。段階は `creating`・`awaiting_first_boot`・`ready`・`deletin… | [ADR](adr/2026-11-20-instance-lifecycle-and-keys.md) |
| 2026-11-20-operation-contract | - Operation の状態は `pending`・`running`・`succeeded`・`failed`・`waiting_for_input`・`canceled` の6つとする。`failed` は再試行… | [ADR](adr/2026-11-20-operation-contract.md) |
| 2026-11-20-organization-api | - 招待制の組織の申請は、`pending` の組織を作る操作（`POST /organizations`）とする。取り下げと却下は、その組織を消す。 | [ADR](adr/2026-11-20-organization-api.md) |
| 2026-11-24-frontend-container-presentational | 画面はコンテナ・プレゼンテーションパターンで2つに分ける。配置は当初 `presentation/<コンテキスト>/` としていたが、この部分は[フロントエンドを機能ごとの構成にする ADR](2026-12-13-f… | [ADR](adr/2026-11-24-frontend-container-presentational.md) |
| 2026-12-01-log-result-values | `result` は操作の結果、ログのレベルは重さとして分け、レベルは `result` から決める。値は次の4つ。 | [ADR](adr/2026-12-01-log-result-values.md) |
| 2026-12-07-delete-interrupted-instance | - 有効な貸出の VM で、作成 Operation が `failed` または `waiting_for_input` の場合、削除を受け付ける。`pending`・`running` の作成と競合する場合は 40… | [ADR](adr/2026-12-07-delete-interrupted-instance.md) |
| 2026-12-08-delete-interrupted-first-boot | - 有効な貸出の VM が `creating` または `awaiting_first_boot` で、作成 Operation が `failed` または `waiting_for_input` の場合、削除を受… | [ADR](adr/2026-12-08-delete-interrupted-first-boot.md) |
| 2026-12-11-persistence-strategy | identity・lending・compute の保存 adapter は sqlc に統一する。管理 DB は SQLite のままとし、現行の migration runner と運用を維持する。 | [ADR](adr/2026-12-11-persistence-strategy.md) |
| 2026-12-13-frontend-feature-structure | Frontend は domain・application・infrastructure・presentation の層分けをやめ、機能（コンテキスト）ごとにまとめる。コンテキスト名は Backend と揃え、`ide… | [ADR](adr/2026-12-13-frontend-feature-structure.md) |

## 未決事項

未決事項の本文・議論・状態は GitHub Issue を正本にします。旧 Q-ID は移行時の参照用です。

| 旧 ID | GitHub Issue |
| --- | --- |
| Q-06 | [#21](https://github.com/Pepper-Steak/PeppeSteak/issues/21) |
| Q-07 | [#22](https://github.com/Pepper-Steak/PeppeSteak/issues/22) |
| Q-08 | [#23](https://github.com/Pepper-Steak/PeppeSteak/issues/23) |
| Q-09 | [#24](https://github.com/Pepper-Steak/PeppeSteak/issues/24) |
| Q-10 | [#26](https://github.com/Pepper-Steak/PeppeSteak/issues/26) |
| Q-11 | [#27](https://github.com/Pepper-Steak/PeppeSteak/issues/27) |
| Q-14 | [#28](https://github.com/Pepper-Steak/PeppeSteak/issues/28) |
| Q-15 | [#34](https://github.com/Pepper-Steak/PeppeSteak/issues/34) |
| Q-16 | [#25](https://github.com/Pepper-Steak/PeppeSteak/issues/25) |
| Q-18 | [#29](https://github.com/Pepper-Steak/PeppeSteak/issues/29) |
| Q-19 | [#30](https://github.com/Pepper-Steak/PeppeSteak/issues/30) |
| Q-20 | [#31](https://github.com/Pepper-Steak/PeppeSteak/issues/31) |
| Q-21 | [#32](https://github.com/Pepper-Steak/PeppeSteak/issues/32) |
| Q-22 | [#33](https://github.com/Pepper-Steak/PeppeSteak/issues/33) |
| Q-23 | [#35](https://github.com/Pepper-Steak/PeppeSteak/issues/35) |
| Q-24 | [#36](https://github.com/Pepper-Steak/PeppeSteak/issues/36) |
| Q-25 | [#37](https://github.com/Pepper-Steak/PeppeSteak/issues/37) |
| Q-26 | [#38](https://github.com/Pepper-Steak/PeppeSteak/issues/38) |
| Q-27 | [#39](https://github.com/Pepper-Steak/PeppeSteak/issues/39) |
| Q-28 | [#40](https://github.com/Pepper-Steak/PeppeSteak/issues/40) |
| Q-29 | [#41](https://github.com/Pepper-Steak/PeppeSteak/issues/41) |
| Q-30 | [#42](https://github.com/Pepper-Steak/PeppeSteak/issues/42) |
| Q-31 | [#43](https://github.com/Pepper-Steak/PeppeSteak/issues/43) |
| Q-32 | [#44](https://github.com/Pepper-Steak/PeppeSteak/issues/44) |
| Q-33 | [#45](https://github.com/Pepper-Steak/PeppeSteak/issues/45) |
