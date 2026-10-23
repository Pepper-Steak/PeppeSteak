# インフラ構成

更新日: 2026-10-23 / 状態: 設計たたき台

実機の配置、公開入口、HTTPS、Route 53 の設定、保存と復旧、停止の影響を扱う。
機器の仕様は [前提と決定の記録](../decisions.md) の F-06〜F-08・F-24・F-30〜F-33、通信制御は [ネットワーク構成](network.md) を参照する。

## 配置

```text
IX3315（ルータ）
├─ IPv4 TCP 80/443         → 管理 VM / Caddy ─→ 既存のサービス（10.98.38.3）
└─ IPv4 TCP 187            → 踏み台 VM / TCP 22

管理ホスト（PowerEdge T110 II / E3-1270 v2 / 32GB / 借用、D-38）
├─ 管理 VM（新設）
│  ├─ Caddy
│  ├─ 管理 UI + Backend API + Worker + 照会専用入口 + ホスト鍵の受付口
│  └─ 管理 DB（SQLite）
├─ 踏み台 VM（新設）
│  └─ OpenSSH
└─ フルリゾルバの VM（新設、配置の案は Q-25）

提供ホスト1（OptiPlex 9020 / i7-4790K / 32GB）→ Proxmox VE → 借り手の VM
提供ホスト2（OptiPlex 3070 / i3-9300T / 32GB / SSD 256GB）→ Proxmox VE → 借り手の VM
提供ホスト3（i3-8100 / 32GB / SSD 512GB / 個人用 VM の退去後に新規インストール、D-39）→ Proxmox VE → 借り手の VM
```

- 管理ホストは PeppeSteak 専用とし、借り手の VM を置かない（D-38）。借用機なので、プロジェクトの終了後は「保存と復旧」の手順で別の機器へ移す。
- 管理 VM と踏み台 VM は貸し手が作る。PeppeSteak は管理ホストの VM を操作せず、管理ホストの Proxmox 認証情報も持たない。
- 管理 VM・踏み台 VM の OS とサイズは Q-02。
- DNS は PeppeSteak 用に新設するフルリゾルバを使う（D-30）。時刻源は PeppeSteak の内部に必ず置き（D-31）、置き場所と提供方法は Q-24。
- 提供ホストは3台とも Proxmox API を個別に登録する。クラスタ化は前提にしない。Proxmox VE の版は Q-20。
- 管理 DB は SQLite とする（D-34）。Caddy の Admin API は管理 VM の loopback だけで待ち受ける。
- 自宅の IPv4 の 80/443 は、現在 10.98.38.3 の既存のサービスへ転送している（F-19）。Caddy へ切り替え、既存のサービスは Caddy から転送する（D-25）。踏み台は TCP 187 で公開する（D-28）。
- 配線と VLAN は [ネットワーク構成](network.md#機器の役割)（D-40、D-41）。
- 計画メンテナンス時の退避先は、貸し手の PC の Hyper-V VM `Hyper-Proxmox` 内の Proxmox とする（D-43）。通常の配置に加えるのは退避先だけで、借り手の VM の配置対象は提供ホスト3台のまま。

## VM の CPU 機能

D-45 に従い、各用途の全対象で公開できる CPU 機能をすべて有効にする。
最低限の命令セット水準と、追加機能を含めて照合するモデルを分けて扱う。最終的な CPU 定義と実機での成立確認は Q-29 による。

| 用途 | 共通機能を確認する対象 | 最低命令セット水準 | 照合の起点 |
| --- | --- | --- | --- |
| 借り手の VM | i7-4790K・i3-9300T・i3-8100 の提供ホスト3台 | x86-64-v3 | `Haswell-noTSX-IBRS` |
| 管理 VM・踏み台 VM・フルリゾルバの VM | E3-1270 v2 の T110 II と、Hyper-V 上の `Hyper-Proxmox` 内の Proxmox | x86-64-v2 | `IvyBridge-IBRS` |

世代別モデルに含まれる機能も、実際に公開できるかを照合する。CPU の製品名や命令セット水準だけで適合を判断しない。
管理用は i5-14600K の物理的な機能ではなく、Hyper-V と KVM を通した管理用 VM から使える機能を比較する。

- 命令・状態管理では `pclmulqdq`・`pcid`・`erms`・`xsaveopt`・`fsgsbase`・`smep`・`rdrand`・`rdtscp`・`x2apic`・`tsc-deadline`・`arat` を照合する。提供用は `invpcid`、管理用は `aes`・`avx`・`xsave`・`f16c` も照合する。この列挙に対象を限定せず、各ホストで公開できる他の機能も比較する。
- 脆弱性対策の `spec-ctrl`・`ssbd`・`stibp`・`md-clear`・`flush-l1d` なども、全対象で利用できるものを公開する。`arch-capabilities` などの MSR はフラグの有無だけでなく値も照合し、脆弱性がないと伝える機能は全対象の実際の状態と一致させる。対策を無効化して性能を上げる設定は使わない。
- `pdpe1gb`、VMX による入れ子の仮想化、PMU、TSC 関連の機能も確認対象に含める。依存する機能・ホスト設定・隔離・時刻同期・復元の条件を確かめ、一括でフラグを有効にするだけで成立したとは扱わない。`pdpe1gb` の公開と、ゲストでの 1 GiB ページの利用設定も別々に確認する。
- ホストによって異なる追加機能をテンプレートに持たせない。必要な追加フラグは `/etc/pve/virtual-guest/cpu-models.conf` のカスタム CPU モデルにまとめ、同じ用途の全ホストに同じ定義を置く。VM の CPU type は `custom-<モデル名>` を参照する。

### CPU 定義の確認手順

1. 各対象で BIOS・マイクロコード・Proxmox/QEMU/KVM の版、CPU フラグと公開可能な機能を採取する。`/proc/cpuinfo` の共通部分だけで決めず、MSR と KVM が公開できる範囲も照合する。
2. 起点のモデルと実機の差分を調べ、全対象で利用条件を満たす機能を追加する。採用した各機能と、追加できなかった機能の理由を Q-29 の検証結果に残す。CPU モデル・フラグ・物理アドレス幅・machine version を固定し、ホストごとに値が変わる `host` や `phys-bits host` に依存しない。
3. 専用の検証用 VM に適用し、`qm showcmd <検証用VMID> --pretty` で QEMU への指定を確認する。各対象で未対応機能の警告・エラーがなく起動し、ゲストの CPUID・脆弱性対策の表示・各機能を使う処理・時刻同期が成立することを確認する。
4. 提供用は同じ検証用 VM の停止後バックアップを3台すべてで相互復元し、管理用は Q-27 の退避・切り戻しで確認する。既存の個人用 VM は対象に含めない。
5. BIOS・マイクロコード・Proxmox/QEMU/KVM や VM の machine version を更新するときは、公開機能と復元を再確認する。テンプレートだけでなく既存の VM も対象を把握し、CPU 定義の変更は停止・再起動を伴う保守として行う。

機能の意味と公開条件は [QEMU の CPU モデル](https://www.qemu.org/docs/master/system/qemu-cpu-models.html)、
定義形式と追加フラグの制約は Proxmox の [カスタム CPU モデル](https://github.com/proxmox/pve-docs/blob/master/cpu-models.conf.adoc)・[オプション](https://github.com/proxmox/pve-docs/blob/master/generated/cpu-models.conf.5-opts.adoc)を参照する。

## 構築先の要件

上の配置は自宅での構成。他の環境に構築するときに満たす必要があるものを、機種によらない形で示す。
構築の自動化は将来の展望（D-23）で、支援する範囲は Q-23。

| 対象 | 要件 |
| --- | --- |
| ルータ | 業務用相当（D-24）。VLAN、VLAN 間のルーティングと通信制御（IPv4）、借り手 VLAN からの IPv4 NAT と宛先ポートでの遮断、公開 IPv4 の TCP 80/443 と踏み台の SSH の転送、外部から内部 VLAN への IPv6 通信の遮断 |
| スイッチ | 各ホストまで VLAN の trunk を通せること。ルータが直接収容できれば不要 |
| 回線 | IPv4 のポート転送ができる公開 IPv4。固定でなくてもよく、DDNS で追従する |
| ホスト | Proxmox VE。管理 VM・踏み台 VM を置くホストと、借り手の VM を置く提供ホスト |
| DNS | Route 53 で管理するドメイン（D-03） |
| ログイン | OIDC に対応した外部 IdP（D-09） |

自宅の IX3315 の設定は、この要件を満たす参考例として扱う。
初期版では、将来の自動化を妨げないよう次の形にする（設計の提案）。

- 環境ごとに異なる値は、コードに書かず、起動設定か管理 DB に置く。
  - 起動設定: ドメイン、借り手用サブネットと IP の範囲、ホスト鍵の受付口の URL、踏み台の公開名とポート、IdP、既存のサービスへの転送（名前と転送先）。
  - 管理 DB: 提供ホストの接続先と貸出容量、テンプレート（貸し手が画面で登録する）。
- 構築の道具（将来の IaC）が扱うのは、動かない基盤だけにする。
  - 道具が扱うもの: ゾーンの固定のレコード、IAM、Proxmox の bridge と API token、テンプレート、管理 VM・踏み台 VM。
  - 製品が Worker で扱うもの: 公開名の CNAME、借り手の VM、VM ごとの Firewall の設定。両方から同じものを変更しない。

## 貸出容量とストレージ

- 提供ホストごとに、貸出に使える CPU・メモリ・ディスクを貸し手が割当台帳に登録する。ホスト OS と運用の余裕を除いた値にする。
- 配置先は、借り手の上限とホストの空き容量の両方を満たすホストから、説明しやすい規則で選ぶ（例: 空きメモリが多い順）。
- VM のディスクは各提供ホストのローカルストレージに置く。HDD の用途（VM 用かバックアップ用か）は Q-02・Q-09 で決める。
- 停止した VM や貸出終了後のディスクも、削除するまで容量を使用中として数える。
- 9020 のストレージは未指定のため、貸出容量はそれを確認してから決める。8100 は個人用 VM の退去後に新規インストールするため、SSD 512GB からホスト OS と運用の余裕を除いた分を貸出に充てられる。
- 管理ホストのディスク構成は未確認（Q-26）。管理 VM と管理 DB は SSD に置き、空き HDD（F-07）は 3.5 インチベイに積んでバックアップ用に充てる案を Q-09 で決める。

## VM の払い出し

- 貸し手は、Cloud-Init に対応した Linux テンプレートと VM サイズを用意する（Q-07）。クラスタ化しないので、テンプレートは提供ホストごとに同じ定義で用意する。
- テンプレートの CPU type は [VM の CPU 機能](#vm-の-cpu-機能) に従い、提供ホスト3台で同じ定義を参照する（D-45・Q-29）。
- Backend は、検証済みの Ed25519 公開鍵と静的な IP を Cloud-Init で渡す。
- IP は借り手用サブネットの専用範囲から割り当て、DHCP の範囲と重ねない。割当・予備・冷却・解放は割当台帳で追跡する（D-15、D-18）。
- テンプレートの sshd は公開鍵認証だけを受け付け、`PubkeyAcceptedAlgorithms ssh-ed25519` とする。設定はテンプレートの OpenSSH の版で検証する。
- SSH のホスト鍵は VM ごとに生成し、テンプレートに残さない。

### ホスト鍵の受け取り

- テンプレートの `/etc/cloud/cloud.cfg.d/` に、受付口の URL を固定した `phone_home` の設定を置き、`post` は `pub_key_ed25519` と `instance_id` に絞る（D-16）。
- URL は公開名ではなく、管理 VM の管理サービス VLAN の IP を使う。IX の NAT を通ると送信元 IP が変わり、VM を特定できなくなるため。VLAN 間は NAT せずにルーティングする。
- 受付口は、送信元 IP が「初回起動待ち」の VM に割り当てた IP のときだけ、1回だけ受け付ける。送信元 IP は Proxmox Firewall の `ipfilter` で詐称できない。
- 受け取れなかった VM の扱い（接続を止めるか、警告付きで許すか）と再送の手段は Q-21。
- [cloud-init の Phone Home](https://docs.cloud-init.io/en/latest/reference/modules.html)。Proxmox の upload API は `iso`・`vztmpl`・`import` だけを受け付け、VM ごとの snippet は置けない。

## 公開入口と HTTPS

- 外部から到達できるのは、Caddy の 80/443 と踏み台の SSH だけにする。IPv6 では何も公開しない（D-21）。
- 53番は公開しない（D-03）。
- Caddy は登録された名前ごとに、HTTP-01 または TLS-ALPN-01 で証明書を取得する。どちらも外部から 80 または 443 に届く必要がある。[Caddy の自動 HTTPS](https://caddyserver.com/docs/automatic-https)。
- Caddy は既定で Let's Encrypt の他に ZeroSSL も発行元に使う。発行元の固定と CAA は Q-22。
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

| 対象 | 操作 | 理由 |
| --- | --- | --- |
| `iaas.tukushityann.net` の NS | 削除 | 自宅への委任が残っていると、`iaas` 以下を Route 53 が応答しない（F-17） |
| ゾーンの SOA | TTL と minimum を下げる（Q-17） | 否定応答のキャッシュが最大24時間になり、公開直後の名前が引けないことがある |
| `iaas.tukushityann.net` の A | 追加 | 頂点の A への alias（D-20） |
| `jump.iaas.tukushityann.net` の A | 追加 | 頂点の A への alias |

- 頂点の A、メール関係などの既存のレコードは変更しない。
- AAAA は置かない（D-21）。

### Worker の権限

- Worker 専用の IAM の主体を作り、認証情報は管理 VM の Worker だけが持つ。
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

## 保存と復旧

| 対象 | 保持するもの |
| --- | --- |
| 管理 DB | 借り手、貸出、割当台帳、SSH 公開鍵、提供ホスト、VM とホスト鍵、公開名、公開設定、処理履歴 |
| Caddy | 証明書・秘密鍵・ACME アカウント。設定は管理 DB から再生成できる |
| 踏み台 | 構築設定、SSH ホスト鍵、照会専用入口の認証情報。借り手の鍵と許可は持たない |
| 構築設定と秘密情報 | 起動設定、Proxmox の API token、OIDC のクライアント情報、Worker の AWS 認証情報 |
| 借り手の VM | 仮想ディスクのバックアップ。管理 DB とは別に行う（Q-09） |

- SQLite はオンラインバックアップなど、整合性を保てる方法で保存する。保存先・頻度・保存期間は Q-09。
- 復旧では、管理 DB を戻してから、Proxmox・Caddy・Route 53 の状態を照合して再照合を始める。
- Caddy は API で反映した設定を保存し、再起動時はそこから起動できる（`--resume`）。[Caddy の起動方式](https://caddyserver.com/docs/running#using-the-api)。
  - 管理 DB から再生成できるので、保存した設定に頼らない構成でもよい。

## 管理ホストの計画メンテナンス

D-43、D-44 に従い、貸し手が管理用 VM 一式を停止・バックアップ・復元して手動で切り替える。
管理ホストと退避先をクラスタ化せず、共有ストレージ、ライブマイグレーション、自動フェイルオーバーは使わない。
退避先の実機情報は F-27〜F-29・F-32、利用開始の成立条件は Q-27・Q-28、必要容量と許容する停止時間は Q-02・Q-09 を参照する。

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

- 管理 VM・踏み台 VM・フルリゾルバの VM を一式で移す。DNS だけを停止する管理ホストに残さない。時刻源（Q-24）も管理ホストの停止に依存しない形で確保する。
- 管理 DB、Caddy の証明書・秘密鍵・ACME アカウント、踏み台の SSH ホスト鍵、構築設定と認証情報を、上の「保存と復旧」の範囲で引き継ぐ。SQLite のファイルだけを稼働中にコピーしない。
- 管理 VM は 10.187.20.10、踏み台は 10.187.30.22、フルリゾルバは採用した固定 IP（Q-25）を維持する。公開 DNS、IX のポート転送先、テンプレートの `phone_home` URL は切替のために変更しない。
- 借り手の VM とそのディスクは提供ホストに残す。管理ホスト上の借り手 VM 用バックアップ領域（Q-09）は、退避中のサービス提供に必須の保存先にしない。

### 事前に用意するもの

- `Hyper-Proxmox` に仮想化拡張を公開し、ゲスト内の Proxmox で KVM による専用 VM の起動を確認する。[Hyper-V の入れ子の仮想化](https://learn.microsoft.com/en-us/windows-server/virtualization/hyper-v/enable-nested-virtualization)を参照する。Microsoft は Hyper-V 上の非 Microsoft ハイパーバイザをサポート対象としていないため、組合せの動作は Q-27 の実機検証で判断する（[公式のサポート範囲](https://learn.microsoft.com/en-us/windows-server/virtualization/hyper-v/nested-virtualization#non-microsoft-virtualization-on-hyper-v-virtualization)）。
- 元と退避先の Proxmox の版、VM の CPU type・machine version、仮想ディスク・NIC、ストレージと bridge の対応を、往復で復元できる形に揃える。管理用 VM の CPU type は [VM の CPU 機能](#vm-の-cpu-機能) に従い、両方で公開できる共通機能をすべて有効にする。カスタム CPU 定義も復元先に配置する（D-45・Q-20・Q-27・Q-29）。
- Windows と入れ子の Proxmox 自体の分を含めて容量を確保し、復元するディスクと往復のバックアップの作業領域を見積もる。動的拡張 VHDX の上限と、Windows 側の実際の空き容量を別々に確認する（Q-02・Q-09）。
- VLAN 11・20・30 を IX から退避先まで通し、管理用 VM の IP と通信制御を維持する。[退避時のネットワーク](network.md#計画メンテナンス時の退避経路)を参照する（Q-28）。退避先 Proxmox の管理 IP は元ホストと分け、製品にその認証情報を渡さない。
- バックアップは管理ホスト停止中も読み出せる場所に転送し、構成・秘密情報を含めて保護する。PC のスリープ・自動再起動を退避時間に重ねず、PC の停止も管理サービスの停止になる前提で保守時間を確保する。

### 退避と切り戻しの手順

1. 停止時間と既存 SSH・HTTPS 接続の切断を利用者へ案内する。新規の変更依頼の受付を止め、Worker の外部操作を結果確認・進捗保存できる区切りで止める。次に管理用 VM 一式を正常にシャットダウンし、元ホストでの VM の自動起動も無効にする。
2. 停止した VM 一式を `vzdump` でバックアップする。`stop` モードは稼働中の VM を再開する動作があるため、先に明示的にシャットダウンし、バックアップ後もゲストが停止していることを確かめる（[Proxmox のバックアップ仕様](https://raw.githubusercontent.com/proxmox/pve-docs/master/vzdump.adoc)）。PC の自宅 LAN 側から SSH でバックアップを取得し、保護した中継領域（Q-09）への転送と完全性を確認してから、元ホストのネットワークを切り離す。
3. Q-28 の経路を退避先へ切り替える。PC の自宅 LAN 側から退避先 Proxmox の VLAN 11 の管理 IP へ SSH でバックアップを送り、復元する。復元した VM は自動起動させず、CPU・ストレージ・bridge・VLAN と秘密情報の権限を確認する。事前復元した古いコピーを、そのまま稼働させない。
4. 復元した VM を起動する前に、切替先 Proxmox の VM 用 Firewall 等で管理 VM の TCP 80/443 と踏み台の TCP 22 への受信を閉じる。起動時のサービスの自動再開にもこの制限を適用し、フルリゾルバ・時刻同期、管理 DB・API・Worker の順に復旧する。期限切れの貸出の終了、接続・公開の停止、Proxmox・Route 53・Caddy の再照合を先に行う。古い Caddy の保存設定だけで外部公開を再開しない。
5. 管理画面、Web 公開、踏み台の照会と SSH、既存のサービスへの転送、DNS・時刻同期、通信の隔離を確認して入口を開く。その後に管理ホストのメンテナンスを行う。ARP・MAC 学習の更新も確認し、既存接続は張り直す。
6. 切り戻しでは退避先に対して手順1・2を行い、退避中の更新を含む最新のバックアップを元ホストへ戻して手順3〜5を行う。退避前の古いディスクをそのまま起動しない。退避先は VM 一式を停止し、自動起動を無効にしてから経路を戻す。

切替前に失敗した場合は、退避先の停止と隔離を確認してから元の VM を再開する。
退避先で稼働を始めた後は、その最新データを回収して復旧する。回収できない場合はデータ損失の判断（Q-09）が必要で、古いコピーへ機械的に戻さない。
退避先の停止確認ができない間は元の VM を起動しない。

### リハーサルで確認すること

専用の検証用 VM・利用者・公開名で往復を試験し、既存の個人用 VM は対象に含めない。
管理ホストを止めても借り手の VM が稼働し、管理画面・新規 SSH・Web 公開・既存のサービスへの転送・DNS が退避先で使えることを確認する。
退避中に行った変更、切替中に到来した期限、途中の処理の再開、二重起動の防止、借り手から内部への遮断を確認し、転送・復元・再照合を含む往復それぞれの停止時間を測る（Q-09・Q-27・Q-28）。

## 停止の影響

| 停止するもの | 影響 |
| --- | --- |
| 管理ホスト（退避なし） | 管理画面、Web 公開、踏み台経由の SSH、既存のサービスへの転送、管理ホスト上のフルリゾルバが止まる。借り手の VM は動き続ける |
| 管理ホスト（退避完了後） | 退避先で管理サービスを継続する。退避と切り戻しの切替中は管理サービスが止まり、既存接続は切れる |
| 退避中の PC・Hyper-V・Hyper-Proxmox | 退避した管理サービスが止まる。借り手の VM は提供ホストで動き続ける |
| 管理 VM だけ | 管理画面、Web 公開、既存のサービスへの転送が止まる。踏み台は照会できないため新規の SSH 認証を拒否する |
| 提供ホスト | そのホスト上の VM が止まる |
| Route 53 の変更 API | 新しい公開と解除が DNS の段階で止まる。既存の名前解決は続く |
| 自宅回線・IX3315 | すべての外部接続が止まる |

公開 IPv4 が変わると、既存 DDNS が更新して TTL が切れるまで、接続できない時間が生じる。
初期版は計画メンテナンスの手動退避を用意する（D-43、D-44）。予期しない停止からの自動切替は行わない。
