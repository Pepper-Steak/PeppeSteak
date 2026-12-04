# インフラ構成

状態: 設計たたき台

実機の配置、提供ホストの準備、検証環境、公開入口、HTTPS、Route 53 の設定、管理 VM の配置と更新、秘密情報、ログと記録、悪用への対応、保存と復旧、再起動と停電、停止の影響を扱う。
機器の仕様は [事実・決定・未決事項の索引](../decisions.md) から対象別の事実を参照し、通信制御は [ネットワーク構成](network.md) を参照する。

## 配置

```text
IX3315（ルータ）
├─ IPv4 TCP 80/443         → 管理 VM / Caddy ─→ 既存のサービス（10.98.38.3）
└─ IPv4 TCP 187            → 踏み台 VM / TCP 22

管理ホスト（PowerEdge T110 II / E3-1270 v2 / 32GB / 借用、D-38）
├─ 管理 VM（新設）
│  ├─ Caddy
│  ├─ 管理 UI + Backend API + Worker + 照会専用入口 + VM 向けの受付口
│  └─ 管理 DB（SQLite）
├─ 踏み台 VM（新設）
│  └─ OpenSSH
├─ フルリゾルバの VM（新設、配置の案は #37）
└─ 記録用の VM（新設、D-74）

提供ホスト1（OptiPlex 9020 / i7-4790K / 32GB）→ Proxmox VE → 借り手の VM
提供ホスト2（OptiPlex 3070 / i3-9300T / 32GB / SSD 256GB）→ Proxmox VE → 借り手の VM
提供ホスト3（i3-8100 / 32GB / SSD 512GB / 個人用 VM の退去後に新規インストール、D-39）→ Proxmox VE → 借り手の VM、検証用の入れ子の Proxmox（D-70）
```

- 管理ホストは PeppeSteak 専用とし、借り手の VM を置かない（D-38）。借用機なので、プロジェクトの終了後は「保存と復旧」の手順で別の機器へ移す。
- 管理 VM と踏み台 VM は貸し手が作る。PeppeSteak は管理ホストの VM を操作せず、管理ホストの Proxmox 認証情報も持たない。
- 管理 VM・フルリゾルバの VM・記録用の VM の OS は Debian 13、踏み台 VM の OS は OpenBSD とする（D-85）。
- 管理用の VM のサイズは次のとおり（D-87）。退避する3台の合計は 4 vCPU・4 GiB・34 GiB。

  | VM                | vCPU | メモリ | ディスク                                        |
  | ----------------- | ---- | ------ | ----------------------------------------------- |
  | 管理 VM           | 2    | 2 GiB  | 16 GiB                                          |
  | 踏み台 VM         | 1    | 1 GiB  | 10 GiB                                          |
  | フルリゾルバの VM | 1    | 1 GiB  | 8 GiB                                           |
  | 記録用の VM       | 1    | 1 GiB  | 32 GiB（NAPT のアクセスログの量を測って増やす） |
- DNS は PeppeSteak 用に新設するフルリゾルバを使う（D-30）。時刻源は PeppeSteak の内部に必ず置き（D-31）、置き場所と提供方法は #36。
- 提供ホストは3台とも Proxmox API を個別に登録する。クラスタ化は前提にしない。Proxmox VE の版は #31。
- 管理 DB は SQLite とする（D-34）。Caddy の Admin API は管理 VM の loopback だけで待ち受ける。
- 自宅の IPv4 の 80/443 は、現在 10.98.38.3 の既存のサービスへ転送している（F-19）。Caddy へ切り替え、既存のサービスは Caddy から転送する（D-25）。踏み台は TCP 187 で公開する（D-28）。
- 配線と VLAN は [ネットワーク構成](network.md#機器の役割)（D-40、D-41）。
- 計画メンテナンス時の退避先は、貸し手の PC の Hyper-V VM `Hyper-Proxmox` 内の Proxmox とする（D-43）。通常の配置に加えるのは退避先だけで、借り手の VM の配置対象は提供ホスト3台のまま。

## VM の CPU 機能

D-45 に従い、各用途の全対象で公開できる CPU 機能をすべて有効にする。
最低限の命令セット水準と、追加機能を含めて照合するモデルを分けて扱う。最終的な CPU 定義と実機での成立確認は #41 による。

| 用途                                  | 共通機能を確認する対象                                              | 最低命令セット水準 | 照合の起点           |
| ------------------------------------- | ------------------------------------------------------------------- | ------------------ | -------------------- |
| 借り手の VM                           | i7-4790K・i3-9300T・i3-8100 の提供ホスト3台                         | x86-64-v3          | `Haswell-noTSX-IBRS` |
| 管理 VM・踏み台 VM・フルリゾルバの VM | E3-1270 v2 の T110 II と、Hyper-V 上の `Hyper-Proxmox` 内の Proxmox | x86-64-v2          | `IvyBridge-IBRS`     |

世代別モデルに含まれる機能も、実際に公開できるかを照合する。CPU の製品名や命令セット水準だけで適合を判断しない。
管理用は i5-14600K の物理的な機能ではなく、Hyper-V と KVM を通した管理用 VM から使える機能を比較する。

- 命令・状態管理では `pclmulqdq`・`pcid`・`erms`・`xsaveopt`・`fsgsbase`・`smep`・`rdrand`・`rdtscp`・`x2apic`・`tsc-deadline`・`arat` を照合する。提供用は `invpcid`、管理用は `aes`・`avx`・`xsave`・`f16c` も照合する。この列挙に対象を限定せず、各ホストで公開できる他の機能も比較する。
- 脆弱性対策の `spec-ctrl`・`ssbd`・`stibp`・`md-clear`・`flush-l1d` なども、全対象で利用できるものを公開する。`arch-capabilities` などの MSR はフラグの有無だけでなく値も照合し、脆弱性がないと伝える機能は全対象の実際の状態と一致させる。対策を無効化して性能を上げる設定は使わない。
- `pdpe1gb`、VMX による入れ子の仮想化、PMU、TSC 関連の機能も確認対象に含める。依存する機能・ホスト設定・隔離・時刻同期・復元の条件を確かめ、一括でフラグを有効にするだけで成立したとは扱わない。`pdpe1gb` の公開と、ゲストでの 1 GiB ページの利用設定も別々に確認する。
- ホストによって異なる追加機能をテンプレートに持たせない。必要な追加フラグは `/etc/pve/virtual-guest/cpu-models.conf` のカスタム CPU モデルにまとめ、同じ用途の全ホストに同じ定義を置く。VM の CPU type は `custom-<モデル名>` を参照する。

### CPU 定義の確認手順

1. 各対象で BIOS・マイクロコード・Proxmox/QEMU/KVM の版、CPU フラグと公開可能な機能を採取する。`/proc/cpuinfo` の共通部分だけで決めず、MSR と KVM が公開できる範囲も照合する。
2. 起点のモデルと実機の差分を調べ、全対象で利用条件を満たす機能を追加する。採用した各機能と、追加できなかった機能の理由を #41 の検証結果に残す。CPU モデル・フラグ・物理アドレス幅・machine version を固定し、ホストごとに値が変わる `host` や `phys-bits host` に依存しない。
3. 専用の検証用 VM に適用し、`qm showcmd <検証用VMID> --pretty` で QEMU への指定を確認する。各対象で未対応機能の警告・エラーがなく起動し、ゲストの CPUID・脆弱性対策の表示・各機能を使う処理・時刻同期が成立することを確認する。
4. 提供用は同じ検証用 VM の停止後バックアップを3台すべてで相互復元し、管理用は #39 の退避・切り戻しで確認する。既存の個人用 VM は対象に含めない。
5. BIOS・マイクロコード・Proxmox/QEMU/KVM や VM の machine version を更新するときは、公開機能と復元を再確認する。テンプレートだけでなく既存の VM も対象を把握し、CPU 定義の変更は停止・再起動を伴う保守として行う。

機能の意味と公開条件は [QEMU の CPU モデル](https://www.qemu.org/docs/master/system/qemu-cpu-models.html)、
定義形式と追加フラグの制約は Proxmox の [カスタム CPU モデル](https://github.com/proxmox/pve-docs/blob/master/cpu-models.conf.adoc)・[オプション](https://github.com/proxmox/pve-docs/blob/master/generated/cpu-models.conf.5-opts.adoc)を参照する。

## 構築先の要件

上の配置は自宅での構成。他の環境に構築するときに満たす必要があるものを、機種によらない形で示す。
構築の自動化は将来の展望（D-23）で、支援する範囲は #35。

| 対象     | 要件                                                                                                                                                                                                                                                    |
| -------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| ルータ   | 業務用相当（D-24）。VLAN、VLAN 間のルーティングと通信制御（IPv4）、借り手 VLAN からの IPv4 NAT と宛先ポートでの遮断、NAPT の変換の記録と syslog での送信（D-67）、公開 IPv4 の TCP 80/443 と踏み台の SSH の転送、外部から内部 VLAN への IPv6 通信の遮断 |
| スイッチ | 各ホストまで VLAN の trunk を通せること。ルータが直接収容できれば不要                                                                                                                                                                                   |
| 回線     | IPv4 のポート転送ができる公開 IPv4。固定でなくてもよく、DDNS で追従する                                                                                                                                                                                 |
| ホスト   | Proxmox VE。管理 VM・踏み台 VM を置くホストと、借り手の VM を置く提供ホスト                                                                                                                                                                             |
| DNS      | Route 53 で管理するドメイン（D-03）                                                                                                                                                                                                                     |
| ログイン | 外部 IdP。初期版は Google（OIDC）と GitHub（GitHub App）（D-09、D-77）                                                                                                                                                                                  |

自宅の IX3315 の設定は、この要件を満たす参考例として扱う。
管理ホストの外からの死活監視と通知は要件に含めない（D-50）。環境側で置く場合の候補は #42。
初期版では、将来の自動化を妨げないよう次の形にする（設計の提案）。

- 環境ごとに異なる値は、コードに書かず、起動設定か管理 DB に置く。
  - 起動設定: ドメイン、公開名の CNAME の TTL（頂点の A に揃える、D-84）、公開の URL のポート、ACME の発行元、借り手用サブネットと IP の範囲、VM 向けの受付口の URL、照会専用入口の待ち受けのアドレス、踏み台の公開名とポートと内部の IP（D-81、D-83）、IdP（クライアント ID・コールバック URL・GitHub App の ID、D-77）、既存のサービスへの転送（名前と転送先）。
  - 管理 DB: 提供ホストの接続先と貸出容量、テンプレート（貸し手が画面で登録する）。
- 構築の道具（将来の IaC）が扱うのは、動かない基盤だけにする。
  - 道具が扱うもの: ゾーンの固定のレコード、IAM、Proxmox の bridge と API token、テンプレート、管理 VM・踏み台 VM。
  - 製品が Worker で扱うもの: 公開名の CNAME、借り手の VM、VM ごとの Firewall の設定。両方から同じものを変更しない。

## 貸出容量とストレージ

- 提供ホストごとに、貸出に使える CPU・メモリ・ディスクを貸し手が割当台帳に登録する。値は構築時に測り、次の規則で出す（D-89）。

  | 資源     | 規則                                                                                        | 当てはめた目安                           |
  | -------- | ------------------------------------------------------------------------------------------- | ---------------------------------------- |
  | CPU      | スレッド数の2倍までの vCPU                                                                  | 9020: 16、3070: 8、8100: 6               |
  | メモリ   | 割り当て過ぎにしない。物理メモリ（`free`）からホスト用の 4 GiB を除く                       | 9020: 28 GiB、3070: 28 GiB、8100: 20 GiB |
  | ディスク | 割り当て過ぎにしない。thin pool（`lvs`）からテンプレート・metadata・1割の余裕を除く（D-65） | 実際の thin pool で出す                  |

  8100 は、検証用の入れ子の Proxmox の 2 vCPU・8 GiB・128 GiB（D-88）も除く。
- 配置先は、借り手の上限とホストの空き容量の両方を満たすホストから、説明しやすい規則で選ぶ（例: 空きメモリが多い順）。
- VM のディスクは、各提供ホストの SSD の LVM-thin に置く（D-64）。提供ホストのディスクはすべて SSD（F-36）。HDD は借り手の VM のディスクに使わず、バックアップに充てる（D-89、置き場は #24）。
- thin pool のゼロ埋めが有効なことを、VM を置く前に確かめる。新しく割り当てるブロックがゼロで埋まるので、削除した借り手の VM のデータが新しい VM から読めない。
- 割当台帳では VM のディスクを仮想的な大きさで数え、割り当て過ぎをしない。貸出容量は thin pool からテンプレート・metadata・余裕を除いた値にする（D-65）。
- snapshot は使わない。VM はテンプレートから full clone で作り、テンプレートに依存させない。
- テンプレートのディスクは `discard=on`・`ssd=1` とし、ゲストの TRIM でブロックを pool に戻す。
- Worker は storage の使用率を読み、80%を超えたら要対応に出す。
- 停止した VM や貸出終了後のディスクも、削除するまで容量を使用中として数える。
- 9020 の SSD の容量は未確認で、構築時に測る。8100 は個人用 VM の退去後に新しく入れるので、インストーラで root を小さくし、thin pool を広く取る。root には OS しか置かない（D-89）。
- 管理ホストのディスク構成は未確認（#38）。管理 VM と管理 DB は SSD に置き、空き HDD（F-07）は 3.5 インチベイに積んでバックアップ用に充てる案を #24 で決める。

## 検証環境

D-70〜D-72 に従う。開発中にチームが更新し、本番とは名前・証明書・認証情報・データを分ける。

```text
提供ホスト3（8100）
└─ 検証用の入れ子の Proxmox（pool peppesteak の外、VLAN 120）
   ├─ 検証用の管理 VM（Caddy・管理アプリ・管理 DB）  ← TCP 8443（HTTPS）、TCP 2222（更新用の SSH）
   ├─ 検証用の踏み台                              ← TCP 188
   └─ 試験用の VM
```

- 入れ子の Proxmox は貸し手が作り、チームに root を渡す。本番の Worker の token からは見えない（D-60）。入れ子の分は 8100 の貸出容量から除く。
- 入れ子の Proxmox の VM は 2 vCPU・メモリ 8 GiB・ディスク 128 GiB とし、CPU の仮想化機能（`vmx`）を見せる（D-88）。中身の見積もり:

  | 中身                    | vCPU   | メモリ     | ディスク    |
  | ----------------------- | ------ | ---------- | ----------- |
  | 入れ子の Proxmox 自体   |        | 2 GiB      | 16 GiB      |
  | 検証用の管理 VM         | 2      | 2 GiB      | 16 GiB      |
  | 検証用の踏み台          | 1      | 1 GiB      | 10 GiB      |
  | テンプレート（2つほど） |        |            | 10 GiB      |
  | 試験用の VM（3台）      | 1 ずつ | 1 GiB ずつ | 20 GiB ずつ |
- 入れ子の Proxmox の NIC は、中の VM の MAC を通せるよう、提供ホストの側で MAC の制限を掛けない。
- 管理 UI は `https://stg.iaas.tukushityann.net:8443`、試験用の公開名は `*.stg.iaas.tukushityann.net`。証明書は Caddy の内部 CA で発行する。
- Route 53 の IAM ユーザー（`*.stg.iaas.tukushityann.net` の CNAME だけ）、IdP のクライアント、Proxmox の token は検証用に別に発行する。検証用の Google Cloud のプロジェクトと GitHub App は開発チームで持ち、GitHub App は Pepper-Steak の GitHub の Org に置く（D-77）。管理 DB には試験用のデータだけを置く。
- チームは TCP 2222 から、[更新の手順](#更新の手順)と同じ手順で更新する。入れ子の Proxmox の管理画面へは、検証用の管理 VM を経由した SSH の転送で入る。
- 実機との違い（CPU のモデルなど）と ACME の実際の発行は、公開前に本番で専用の貸出・VM・公開名を使って確かめる。公開と解除を繰り返すときは Let's Encrypt の staging を使う。

## 提供ホストの準備

構築時に、貸し手が3台それぞれに行う。将来は IaC（D-23）で行う。

1. VM 用の LVM-thin の thin pool で、`lvs -S 'lv_attr =~ ^t' -o lv_name,zero` の結果に `zero` があることを確かめる。なければ VM を置く前に `lvchange --zero y` で有効にする（D-64）。
2. データセンターの `next-id` に、そのホストの VMID の範囲を設定する（D-63）。
3. pool `peppesteak` と `peppesteak-templates` を作り、テンプレートを `peppesteak-templates` に入れる。
4. パスワードを持たない `peppesteak@pve` と、権限を分離した token `peppesteak@pve!worker`（期限は1年、D-55）を作り、両方に D-60 の ACL を付ける。token は管理 VM の credstore に置く（D-54）。
5. データセンターとホストの Firewall を、[ネットワーク構成](network.md#proxmox-firewall) のとおりに設定する（D-62）。
6. `/etc/pve/pve-root-ca.pem` を SSH で取り出し、API の接続先（`https://<基盤管理の IP>:8006`）と一緒に、管理画面で Host に登録する（D-61）。接続先の IP が証明書の SAN に入っていることを確かめる。

| ACL のパス                   | ロール（D-60）                                                                                                            |
| ---------------------------- | ------------------------------------------------------------------------------------------------------------------------- |
| `/pool/peppesteak`           | 自作のロール。`VM.Allocate`・`VM.Audit`・`VM.PowerMgmt` と、`VM.Config` の CPU・Memory・Disk・Network・Options・Cloudinit |
| `/pool/peppesteak-templates` | `PVETemplateUser`                                                                                                         |
| VM 用の storage              | `PVEDatastoreUser`                                                                                                        |
| 借り手の VLAN の bridge      | `PVESDNUser`                                                                                                              |
| `/`（下位に伝えない）        | `Sys.Audit` だけを持つ自作のロール                                                                                        |

権限の名前と bridge の ACL のパスは、採用する Proxmox VE の版（#31）で確かめる。[API の権限](https://pve.proxmox.com/pve-docs/api-viewer/)、[利用者と権限](https://pve.proxmox.com/pve-docs/chapter-pveum.html)、[証明書](https://pve.proxmox.com/pve-docs/chapter-sysadmin.html)。

## VM の払い出し

- 貸し手は、Cloud-Init に対応した Linux テンプレートと VM サイズを用意する（#22）。クラスタ化しないので、テンプレートは提供ホストごとに同じ定義で用意する。
- テンプレートの CPU type は [VM の CPU 機能](#vm-の-cpu-機能) に従い、提供ホスト3台で同じ定義を参照する（D-45・#41）。
- Backend は、検証済みの Ed25519 公開鍵（個人の貸出なら本人、組織なら作成時に所属の有効なメンバー全員のもの）と静的な IP を、Cloud-Init で渡す（D-81）。OS アカウントは全員で1つを共有する。
- IP は借り手用サブネットの専用範囲から割り当て、DHCP の範囲と重ねない。割当・予備・冷却・解放は割当台帳で追跡する（D-15、D-18）。
- テンプレートの sshd は公開鍵認証だけを受け付け、`PubkeyAcceptedAlgorithms ssh-ed25519` とする。設定はテンプレートの OpenSSH の版で検証する。
- テンプレートには鍵の照会（D-81）を入れておく。手順は [鍵の照会](#鍵の照会)。
- SSH のホスト鍵は VM ごとに生成し、テンプレートに残さない。
- VM サイズには NIC の `rate` とディスクの上限を含め、Worker が作成時に設定して照合で直す（D-66）。値は #22。

### ホスト鍵の受け取り

- テンプレートの `/etc/cloud/cloud.cfg.d/` に、受付口の URL を固定した `phone_home` の設定を置き、`post` は `pub_key_ed25519` と `instance_id` に絞る（D-16）。
- URL は公開名ではなく、管理 VM の管理サービス VLAN の IP を使う。IX の NAT を通ると送信元 IP が変わり、VM を特定できなくなるため。VLAN 間は NAT せずにルーティングする。
- VM 向けの受付口は、送信元 IP が「初回起動待ち」の VM に割り当てた IP のときだけ、1回だけ受け付ける。送信元 IP は Proxmox Firewall の `ipfilter` で詐称できない。
- 受け取れなかった VM の扱い（接続を止めるか、警告付きで許すか）と再送の手段は #32。
- [cloud-init の Phone Home](https://docs.cloud-init.io/en/latest/reference/modules.html)。Proxmox の upload API は `iso`・`vztmpl`・`import` だけを受け付け、VM ごとの snippet は置けない。

### 鍵の照会

D-81 に従い、テンプレートに次を入れる。照会がオフの VM には受付口が何も返さないので、テンプレートは1種類でよい。

- sshd の設定: `AuthorizedKeysCommand <照会のスクリプト> %u %f` と、`AuthorizedKeysCommandUser <照会だけに使う権限のないユーザー>`。
- 照会のスクリプト: VM 向けの受付口へ fingerprint を送り、返った行をそのまま出す。5秒で打ち切り、失敗したら何も出さない。sshd はそのとき VM の中の `authorized_keys` だけで判断する。
- 受付口の URL は、ホスト鍵の受け取りと同じく管理 VM の管理サービス VLAN の IP とする。
- sshd は、スクリプトとその親ディレクトリが root の所有で、他から書き込めないことを求める。テンプレートの OS ごとに実機で確かめる（#22）。
- [sshd_config の AuthorizedKeysCommand](https://man.openbsd.org/sshd_config#AuthorizedKeysCommand)。

## 公開入口と HTTPS

- 外部から到達できるのは、Caddy の 80/443 と踏み台の SSH だけにする。IPv6 では何も公開しない（D-21）。
- 53番は公開しない（D-03）。
- Caddy は登録された名前ごとに、HTTP-01 または TLS-ALPN-01 で証明書を取得する。どちらも外部から 80 または 443 に届く必要がある。[Caddy の自動 HTTPS](https://caddyserver.com/docs/automatic-https)。
- Caddy は既定で Let's Encrypt の他に ZeroSSL も発行元に使う。発行元の固定と CAA は #33。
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

| 対象                              | 操作                                                      | 理由                                                                                       |
| --------------------------------- | --------------------------------------------------------- | ------------------------------------------------------------------------------------------ |
| `iaas.tukushityann.net` の NS     | 削除                                                      | 自宅への委任が残っていると、`iaas` 以下を Route 53 が応答しない（F-17）                    |
| ゾーンの SOA                      | TTL と minimum を、頂点の A の TTL（300）に揃える（D-84） | 86400 のままだと否定応答のキャッシュが最大24時間になり、公開直後の名前が引けないことがある |
| `iaas.tukushityann.net` の A      | 追加                                                      | 頂点の A への alias（D-20）                                                                |
| `jump.iaas.tukushityann.net` の A | 追加                                                      | 頂点の A への alias                                                                        |
- 頂点の A、メール関係などの既存のレコードは変更しない。
- AAAA は置かない（D-21）。

### Worker の権限

- Worker 専用の IAM ユーザーを作り、アクセスキーは管理 VM の systemd の credentials で渡す（D-54、D-56）。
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

## IdP の登録

D-77・D-80 に従い、構築時に貸し手が自分の個人アカウントで登録する。検証環境の分は開発チームで別に登録し、GitHub App は Pepper-Steak の GitHub の Org に置く。

| IdP    | 登録するもの                                                                          | 設定                                                                                                                                                                                                                                                                       |
| ------ | ------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Google | Google Cloud のプロジェクトと、種類が「ウェブ アプリケーション」の OAuth クライアント | 承認済みのリダイレクト URI は Google 用のコールバック URL だけ。スコープは `openid` と `profile`。同意画面は外部向け・本番の公開ステータス                                                                                                                                 |
| GitHub | public（Any account）の GitHub App                                                    | Callback URL は GitHub 用のコールバック URL だけ。権限は Organization の Members の読み取りだけ。Webhook の Active・device flow・インストール時の利用者の認可は無効、Expire user authorization tokens は有効のまま。GitHub の Org の同期（D-80）のため、App の秘密鍵を作る |
- 作成したら、次を確かめる。
  - App の利用者のトークンで `GET /user` が読めること。
  - GitHub App で2つのクライアントシークレットと2つの秘密鍵を同時に有効にできること（[入れ替え](#入れ替え)の前提）。
  - installation token の `GET /orgs/{org}/members` が、Org で公開していないメンバーも返すこと。
- GitHub の Org 連携の組織を作る前に、その Org の owner が App をインストールし、Members の読み取りを承認する。App の権限を後から足したときも、インストール先で承認し直す必要がある。
- クライアントシークレットと App の秘密鍵は [秘密情報](#秘密情報)の手順で credstore に置く。

## 管理 VM の配置と更新

D-52・D-53 に従う。本番の管理 VM は、貸し手が自宅 LAN から手で更新する。開発中にチームが更新するのは別の検証環境とする（D-70）。

```text
/opt/peppesteak/releases/<版>/peppesteak   # UI とマイグレーションの SQL を埋め込んだバイナリ
/opt/peppesteak/current -> releases/<版>
/etc/peppesteak/                           # 起動設定
/etc/credstore/peppesteak.*                # 秘密情報（D-54）
/var/lib/peppesteak/                       # 管理 DB と、マイグレーションの前の複製
```

- 専用のシステムユーザーで動かす。systemd の `ProtectSystem=strict`・`NoNewPrivileges` などの制限で、書き込める場所を `/var/lib/peppesteak/` に絞る。
- unit は `Type=notify` とする。管理 DB を開き、スキーマの版を確かめ、listener を開き、起動時のローカルの処理（D-48）を終えてから `READY=1` を送る。落ちたときは `Restart=on-failure` で再起動する。
- watchdog と `/healthz` は置かない。Worker だけの停止は要対応で示す（D-50）。[systemd.service](https://www.freedesktop.org/software/systemd/man/latest/systemd.service.html)。
- Caddy は loopback の Admin API だけを持つ基本の設定で起動し、経路は Worker が反映する（D-48、D-51）。

### 更新の手順

1. 自宅 LAN の PC で、版のタグからバイナリをビルドする。
2. SSH で管理 VM の `releases/<版>/` へ送る（D-42）。管理 VM からは取りに行かない。
3. サービスを止め、`current` を新しい版へ切り替えて起動する。`systemctl start` は `READY=1` を待つので、マイグレーションや起動の失敗はここで分かる。
4. 管理 UI を開き、要対応（D-50）が出ていないことを確かめる。

直前の版は `releases/` に残す。

### マイグレーション

Ent のスキーマから golang-migrate の形式で SQL を生成し、バイナリに埋め込む。起動時、受け付けを始める前に次の順で進める。

1. DB がバイナリの知らない版のときと、適用に失敗した印が残っているときは、何もせずに起動を止める。
2. 未適用のものがあり、その更新の前の複製がまだないときだけ、[`VACUUM INTO`](https://www.sqlite.org/lang_vacuum.html#vacuuminto) で管理 DB を `/var/lib/peppesteak/` に複製する。既にある複製は上書きしない。`Restart=on-failure` で起動が繰り返されても、途中まで適用した状態で複製を置き換えないため。
3. ファイルごとにトランザクションで適用する（[golang-migrate の SQLite ドライバ](https://github.com/golang-migrate/migrate/tree/master/database/sqlite)の既定）。

- 前に進めるだけにし、down は書かない。
- 戻すのは更新の直後だけとし、前の版のバイナリと適用前の複製を組にして戻す。更新の後に行った変更は失われる。それ以降は修正版を出して前に進める。

## 秘密情報

D-54〜D-56 に従う。[OWASP の Secrets Management](https://cheatsheetseries.owasp.org/cheatsheets/Secrets_Management_Cheat_Sheet.html) を基準にする。

| 秘密情報                                           | 使う部分    | 期限                    |
| -------------------------------------------------- | ----------- | ----------------------- |
| Proxmox の API token（提供ホストごと）             | Worker      | 1年                     |
| Route 53 用の AWS のアクセスキー                   | Worker      | なし。年に1回入れ替える |
| Google の OAuth クライアントのシークレット（D-77） | API         | なし。年に1回入れ替える |
| GitHub App のクライアントシークレット（D-77）      | API         | なし。年に1回入れ替える |
| GitHub App の秘密鍵（D-80）                        | Worker・API | なし。年に1回入れ替える |
- `/etc/credstore/` に root だけが読めるファイルとして置き、unit の `LoadCredential=` で渡す。credentials は子プロセスに引き継がれず、他のサービスから見えない。[systemd の credentials](https://systemd.io/CREDENTIALS/)。
- 環境変数・起動設定のファイル・管理 DB・リポジトリには置かない。Vault などの secrets manager と `LoadCredentialEncrypted=` は使わない。
- ACME アカウントの鍵と証明書の秘密鍵は Caddy が自分のデータの置き場で管理する。
- 検証環境（D-72）には本番と別の秘密情報を発行する。

### 入れ替え

- 各秘密情報の期限か次の入れ替え日を起動設定に書く。30日前から要対応に出る（D-55）。
- 入れ替えるのは、年に1回、運用に関わる人が代わったとき、漏えいの疑いがあるとき。
- 手順は、新しいものを発行し、credstore を書き換えて再起動し、古いものを無効にする。credentials は実行中に変わらないので再起動が要り、影響は管理アプリの更新と同じ。

### 漏えいしたとき

1. 漏れたものを、発行元（Proxmox・AWS・IdP）で無効にする。
2. 新しいものを発行し、credstore を書き換えて再起動する。
3. 外部側の記録で使われ方を確かめる。AWS は CloudTrail のイベント履歴、Proxmox は API のアクセスログ。`iaas.tukushityann.net` の配下に、登録していない CNAME が作られていないかも確かめる。
4. 漏れた値がリポジトリやログに残っていれば消す。

## ログと記録

D-73〜D-76 に従う。[OWASP の Logging Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Logging_Cheat_Sheet.html) を基準にする。

| 記録                                                                | 置き場                                                             | 期間 |
| ------------------------------------------------------------------- | ------------------------------------------------------------------ | ---- |
| アプリのログ（`log/slog` の JSON。VM の鍵の照会の記録を含む、D-81） | 管理 VM の journald。記録用の VM にも送る                          | 90日 |
| 監査の記録                                                          | 管理 DB（追記だけ）。アプリのログにも出す                          | 1年  |
| IP と公開名の割当の履歴（D-67）                                     | 管理 DB                                                            | 1年  |
| NAPT のアクセスログ（借り手の VLAN だけ）                           | 記録用の VM                                                        | 90日 |
| 踏み台の sshd のログ                                                | 踏み台の syslogd（`/var/log/authlog`、D-85）。記録用の VM にも送る | 90日 |
- 記録用の VM（10.187.20.40）はインターネットに公開せず、IX・管理 VM・踏み台からの syslog だけを受ける。管理 VM や踏み台が乗っ取られても写しが残る。
- 期間を過ぎたものは消す。管理 DB の記録は Worker が、ファイルは journald と logrotate の設定（OpenBSD の踏み台は newsyslog）で消す。何を記録して何日残すかは、利用案内で借り手に知らせる。
- 時刻（UTC）はすべての機器で同期させる。苦情の時刻と照らすときは時差に注意する。
- セッションの検証子・cookie・招待のトークン・ID Token・秘密情報は記録しない（D-73）。
- 既知の制約: IX からの syslog は UDP で、PeppeSteak の VLAN の中の送信は暗号化しない。記録用の VM は計画メンテナンスの退避に含めないので、退避中の NAPT のログは IX のメモリにしか残らない。管理 VM の root を取られると、管理 DB の監査の記録は書き換えられる。

## 悪用への対応

D-66〜D-69 に従う。

- 記録は、IX の NAPT のアクセスログ（借り手の VLAN の送信元だけ）、製品が残す IP と公開名の割当の履歴、VM の鍵の照会の記録。NAPT のアクセスログと鍵の照会の記録は90日、割当の履歴は管理 DB に1年残す（[ログと記録](#ログと記録)）。
- 外向きの接続を記録していることは、利用案内で借り手に知らせる。

1. 苦情に書かれた時刻（時差に注意する）、公開 IP、宛先、送信元のポートか URL を確かめる。
2. NAPT のアクセスログから内部の IP を引き、製品の IP の割当の履歴で VM と借り手を特定する。URL なら、公開名の履歴で貸出を特定する。組織の VM なら、アプリのログにある鍵の照会の記録（D-81）で、その時刻の前後にどのメンバーの鍵が使われたかを確かめる。
3. 貸出を一時停止する（D-68）。公開・踏み台からの接続・VM が止まり、ディスクと公開名は残る。
4. 借り手に連絡し、結果に応じて再開するか、貸出を終了する。

## 保存と復旧

| 対象               | 保持するもの                                                                              |
| ------------------ | ----------------------------------------------------------------------------------------- |
| 管理 DB            | 借り手、貸出、割当台帳、SSH 公開鍵、提供ホスト、VM とホスト鍵、公開名、公開設定、処理履歴 |
| Caddy              | 証明書・秘密鍵・ACME アカウント。設定は管理 DB から再生成できる                           |
| 踏み台             | 構築設定と SSH ホスト鍵。借り手の鍵と許可、照会の秘密情報は持たない（D-02、D-83）         |
| 構築設定と秘密情報 | 起動設定、Proxmox の API token、IdP のクライアント情報、Worker の AWS 認証情報            |
| 借り手の VM        | 仮想ディスクのバックアップ。管理 DB とは別に行う（#24）                                   |
- SQLite はオンラインバックアップなど、整合性を保てる方法で保存する。保存先・頻度・保存期間は #24。
- 管理 VM と管理 DB のバックアップには秘密情報とセッションの検証子のハッシュが含まれるので、暗号化して読める人を絞る（D-54、方法は #24）。
- 復旧では、管理 DB を戻してから、Proxmox・Caddy・Route 53 の状態を照合して再照合を始める。
- 借り手の VM をバックアップから復元するときは、先に割当台帳で IP を予約する。台帳を通さずに復元しない（D-46）。
- Caddy は保存した設定での起動（`--resume`）を使わない。起動時は Worker が期限切れの貸出を終了処理中にしてから、有効な貸出の公開だけから設定を生成して反映する（D-48）。[Caddy の起動方式](https://caddyserver.com/docs/running#using-the-api)。
- Caddy だけが再起動して基本の設定に戻ったときは、Worker が30秒以内に反映し直す（D-51）。

## 再起動と停電

UPS はなく（F-34）、停電は全機器の突然の電源断として扱う（D-48）。

- 管理ホストと提供ホスト3台の BIOS で、AC 電源の復帰時に電源を入れる設定にする。
- 管理ホストでは管理用 VM だけを `onboot=1` にし、`startup` の order でフルリゾルバ → 管理 VM → 踏み台の順に起動する。起動順は同じホストの中でしか効かない（[Proxmox の自動起動](https://pve.proxmox.com/pve-docs/chapter-qm.html)）。時刻源の置き場所は #36。
- 借り手の VM は、Worker が希望する状態を写した `onboot` で起動する（D-47）。提供ホストは管理 VM より先に起動してよい。
- 管理 VM が起動すると、Worker は期限切れの貸出を管理 DB で終了処理中にし、Caddy の設定を反映してから、外部での終了処理と Proxmox・Route 53・Caddy の照合を続ける。提供ホストや回線が遅れて戻っても、管理 UI は先に使える（D-48）。
- 管理 DB の SQLite は WAL と `synchronous=FULL` を使う。`NORMAL` では電源断で直前のコミットを失いうる（[SQLite の synchronous](https://www.sqlite.org/pragma.html#pragma_synchronous)）。VM のディスクのキャッシュは既定の `No cache` から変えない。

### 管理用の VM の OS の更新

D-86 に従い、セキュリティ更新を自動で入れ、再起動が要るときだけ夜間に自動で再起動する。時刻は設計の提案。

| VM                             | 更新                                                 | 再起動（日本時間） |
| ------------------------------ | ---------------------------------------------------- | ------------------ |
| フルリゾルバの VM（Debian 13） | `unattended-upgrades`。Debian のセキュリティ更新だけ | 4:00               |
| 記録用の VM（Debian 13）       | 同上                                                 | 4:10               |
| 管理 VM（Debian 13）           | 同上                                                 | 4:20               |
| 踏み台 VM（OpenBSD）           | cron で毎日 `syspatch`。修正を当てた日に再起動する   | 4:30               |
- Debian の VM は `Unattended-Upgrade::Automatic-Reboot` と `Automatic-Reboot-Time` で、再起動が要るときだけ再起動する。
- 再起動の間は、フルリゾルバでは名前解決、記録用の VM では syslog の受信が止まる。管理 VM では管理画面・Web 公開・踏み台の新しい認証が止まり、踏み台では確立済みの SSH 接続が切れる（[停止の影響](#停止の影響)）。
- 踏み台 VM の版の更新（`sysupgrade`）は、修正が出る直近の2つの版から外れないよう、貸し手が遅くとも1年ごとに手で行う（D-85）。
- 夜間に再起動しうることは、利用案内で借り手に知らせる。

### 提供ホストの保守

- 貸し手は、保守する提供ホストを製品で「保守中」にする（D-49）。保守中のホストは新しい VM の配置先にならず、Worker は VM の中からの shutdown を判定しない。
- 共有ストレージがないため、ライブマイグレーションはしない。保守の時間と VM の停止を借り手へ知らせる（#26）。
- ホストを正常に再起動すると、Proxmox が VM を停止順に止める。`onboot` は変わらないので、ホストが戻ると希望する状態が起動の VM は起動する（D-47）。

## 管理ホストの計画メンテナンス

D-43、D-44 に従い、貸し手が管理用 VM 一式を停止・バックアップ・復元して手動で切り替える。
管理ホストと退避先をクラスタ化せず、共有ストレージ、ライブマイグレーション、自動フェイルオーバーは使わない。
退避先の実機情報は F-27〜F-29・F-32、利用開始の成立条件は #39・#40、管理用の VM のサイズは D-87、許容する停止時間は #24 を参照する。

```mermaid
flowchart LR
    Main[管理ホスト / T110 II] -->|停止後のバックアップを復元| Nested
    subgraph PC[貸し手の PC / Windows・Hyper-V]
        subgraph Nested[Hyper-Proxmox / Proxmox VE]
            Control[管理 VM]
            Jump[踏み台 VM]
            DNS[フルリゾルバの VM]
        end
    end
    Nested -->|停止後の最新バックアップを復元| Main
```

### 退避に含める範囲

- 管理 VM・踏み台 VM・フルリゾルバの VM を一式で移す。記録用の VM は移さない（D-74）。DNS だけを停止する管理ホストに残さない。時刻源（#36）も管理ホストの停止に依存しない形で確保する。
- 管理 DB、Caddy の証明書・秘密鍵・ACME アカウント、踏み台の SSH ホスト鍵、構築設定と認証情報を、上の「保存と復旧」の範囲で引き継ぐ。SQLite のファイルだけを稼働中にコピーしない。
- 管理 VM は 10.187.20.10、踏み台は 10.187.30.22、フルリゾルバは採用した固定 IP（#37）を維持する。公開 DNS、IX のポート転送先、テンプレートの `phone_home` URL は切替のために変更しない。
- 借り手の VM とそのディスクは提供ホストに残す。管理ホスト上の借り手 VM 用バックアップ領域（#24）は、退避中のサービス提供に必須の保存先にしない。

### 事前に用意するもの

- `Hyper-Proxmox` に仮想化拡張を公開し、ゲスト内の Proxmox で KVM による専用 VM の起動を確認する。[Hyper-V の入れ子の仮想化](https://learn.microsoft.com/en-us/windows-server/virtualization/hyper-v/enable-nested-virtualization)を参照する。Microsoft は Hyper-V 上の非 Microsoft ハイパーバイザをサポート対象としていないため、組合せの動作は #39 の実機検証で判断する（[公式のサポート範囲](https://learn.microsoft.com/en-us/windows-server/virtualization/hyper-v/nested-virtualization#non-microsoft-virtualization-on-hyper-v-virtualization)）。
- 元と退避先の Proxmox の版、VM の CPU type・machine version、仮想ディスク・NIC、ストレージと bridge の対応を、往復で復元できる形に揃える。管理用 VM の CPU type は [VM の CPU 機能](#vm-の-cpu-機能) に従い、両方で公開できる共通機能をすべて有効にする。カスタム CPU 定義も復元先に配置する（D-45・#31・#39・#41）。
- Windows と入れ子の Proxmox 自体の分を含めて容量を確保し、復元するディスクと往復のバックアップの作業領域を見積もる。動的拡張 VHDX の上限と、Windows 側の実際の空き容量を別々に確認する（D-87・#39・#24）。
- VLAN 11・20・30 を IX から退避先まで通し、管理用 VM の IP と通信制御を維持する。[退避時のネットワーク](network.md#計画メンテナンス時の退避経路)を参照する（#40）。退避先 Proxmox の管理 IP は元ホストと分け、製品にその認証情報を渡さない。
- バックアップは管理ホスト停止中も読み出せる場所に転送し、構成・秘密情報を含めて保護する。PC のスリープ・自動再起動を退避時間に重ねず、PC の停止も管理サービスの停止になる前提で保守時間を確保する。

### 退避と切り戻しの手順

1. 停止時間と既存 SSH・HTTPS 接続の切断を利用者へ案内する。新規の変更依頼の受付を止め、Worker の外部操作を結果確認・進捗保存できる区切りで止める。次に管理用 VM 一式を正常にシャットダウンし、元ホストでの VM の自動起動も無効にする。
2. 停止した VM 一式を `vzdump` でバックアップする。`stop` モードは稼働中の VM を再開する動作があるため、先に明示的にシャットダウンし、バックアップ後もゲストが停止していることを確かめる（[Proxmox のバックアップ仕様](https://raw.githubusercontent.com/proxmox/pve-docs/master/vzdump.adoc)）。PC の自宅 LAN 側から SSH でバックアップを取得し、保護した中継領域（#24）への転送と完全性を確認してから、元ホストのネットワークを切り離す。
3. #40 の経路を退避先へ切り替える。PC の自宅 LAN 側から退避先 Proxmox の VLAN 11 の管理 IP へ SSH でバックアップを送り、復元する。復元した VM は自動起動させず、CPU・ストレージ・bridge・VLAN と秘密情報の権限を確認する。事前復元した古いコピーを、そのまま稼働させない。
4. 復元した VM を起動する前に、切替先 Proxmox の VM 用 Firewall 等で管理 VM の TCP 80/443 と踏み台の TCP 22 への受信を閉じる。起動時のサービスの自動再開にもこの制限を適用し、フルリゾルバ・時刻同期、管理 DB・API・Worker の順に復旧する。期限切れの貸出の終了、接続・公開の停止、Proxmox・Route 53・Caddy の再照合を先に行う。古い Caddy の保存設定だけで外部公開を再開しない。
5. 管理画面、Web 公開、踏み台の照会と SSH、既存のサービスへの転送、DNS・時刻同期、通信の隔離を確認して入口を開く。その後に管理ホストのメンテナンスを行う。ARP・MAC 学習の更新も確認し、既存接続は張り直す。
6. 切り戻しでは退避先に対して手順1・2を行い、退避中の更新を含む最新のバックアップを元ホストへ戻して手順3〜5を行う。退避前の古いディスクをそのまま起動しない。退避先は VM 一式を停止し、自動起動を無効にしてから経路を戻す。

切替前に失敗した場合は、退避先の停止と隔離を確認してから元の VM を再開する。
退避先で稼働を始めた後は、その最新データを回収して復旧する。回収できない場合はデータ損失の判断（#24）が必要で、古いコピーへ機械的に戻さない。
退避先の停止確認ができない間は元の VM を起動しない。

### リハーサルで確認すること

専用の検証用 VM・利用者・公開名で往復を試験し、既存の個人用 VM は対象に含めない。
管理ホストを止めても借り手の VM が稼働し、管理画面・新規 SSH・Web 公開・既存のサービスへの転送・DNS が退避先で使えることを確認する。
退避中に行った変更、切替中に到来した期限、途中の処理の再開、二重起動の防止、借り手から内部への遮断を確認し、転送・復元・再照合を含む往復それぞれの停止時間を測る（#24・#39・#40）。

## 停止の影響

| 停止するもの                        | 影響                                                                                                                                                                                                         |
| ----------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| 管理ホスト（退避なし）              | 管理画面、Web 公開、踏み台経由の SSH、既存のサービスへの転送、管理ホスト上のフルリゾルバが止まる。借り手の VM は動き続ける                                                                                   |
| 管理ホスト（退避完了後）            | 退避先で管理サービスを継続する。退避と切り戻しの切替中は管理サービスが止まり、既存接続は切れる                                                                                                               |
| 退避中の PC・Hyper-V・Hyper-Proxmox | 退避した管理サービスが止まる。借り手の VM は提供ホストで動き続ける                                                                                                                                           |
| 管理 VM だけ                        | 管理画面、Web 公開、既存のサービスへの転送が止まる。踏み台は照会できないため新規の SSH 認証を拒否する                                                                                                        |
| 管理アプリの更新・再起動            | 管理画面と踏み台の新規の SSH 認証が止まる。Web 公開、既存のサービスへの転送、借り手の VM、確立済みの SSH は続く（D-52）                                                                                      |
| Caddy だけの再起動                  | Worker が設定を反映し直すまで（最大30秒）、管理画面、Web 公開、既存のサービスへの転送が止まる（D-51）                                                                                                        |
| 提供ホスト                          | そのホスト上の VM が止まる。ホストが戻ると、希望する状態が起動の VM は `onboot` で起動する（D-47）                                                                                                           |
| 停電                                | すべてが止まる。電源の復帰後に各ホストと管理用 VM が起動し、借り手の VM は `onboot` で戻る。停電中に期限が切れた貸出は、Worker が Caddy の設定を反映する前に終了処理中にし、その公開を設定に含めない（D-48） |
| 記録用の VM                         | NAPT のアクセスログと、管理 VM・踏み台のログの写しが届かない。製品のサービスは続く                                                                                                                           |
| Route 53 の変更 API                 | 新しい公開と解除が DNS の段階で止まる。既存の名前解決は続く                                                                                                                                                  |
| 自宅回線・IX3315                    | すべての外部接続が止まる                                                                                                                                                                                     |

公開 IPv4 が変わると、既存 DDNS が更新して TTL が切れるまで、接続できない時間が生じる。
管理ホスト・管理 VM・自宅の回線が止まっても、製品から誰にも知らされない。貸し手が画面を開くか、借り手からの連絡で気づく（D-50）。
初期版は計画メンテナンスの手動退避を用意する（D-43、D-44）。予期しない停止からの自動切替は行わない。
