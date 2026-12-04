# DDD と依存関係

状態: 開発の共通方針

Backend、Worker、Frontend、E2E の全体を DDD に沿って実装する（D-01）。
[PRD](../PRD.md) の貸出・利用・終了の意味をコードの中心に置き、技術製品の構造から業務モデルを決めない。
初期は1つの Backend と管理 DB からなるモジュラーモノリスとし、コンテキストの境界を package と公開契約で守る。

## コンテキストと用語

| コンテキスト | 責任と用語 | 集約の候補 |
| --- | --- | --- |
| identity | 貸し手、利用者、外部 ID（外部の認証で確かめた発行元と主体）との紐付け、招待、組織（種類・申請・組織の管理者・メンバーと所属の経路）、外部のグループ（Workspace のドメイン・GitHub の Org）との連携、SSH 公開鍵と fingerprint | User、Invitation、Organization |
| lending | 貸出、期限、終了、割当台帳（提供ホストの貸出容量、割当上限、予約、IP の予備と冷却） | Lending、AllocationLedger |
| compute | 提供ホストへの接続、Instance、テンプレート、ホスト鍵、VM の通信許可 | Host、Instance |
| publication | 公開名と保留・冷却、予約名、Endpoint、対象ポート、DNS・経路・TLS の状態 | PublicName、Endpoint |

用語は次のように使い分ける。

| 用語 | 意味 |
| --- | --- |
| 利用者 | 外部 ID でログインする人（User）。貸し手も利用者 |
| 借り手 | 貸出を持つ者。個人（1人の利用者）か組織（D-10） |
| 組織 | PeppeSteak の中で貸し手が承認・作成する借り手。招待制の組織と GitHub の Org 連携の組織がある（D-79、D-80） |
| メンバー | 組織に属する利用者。所属の経路は招待・GitHub の Org・Workspace のドメインのいずれか |
| 組織の管理者 | 招待制の組織のメンバーを管理するメンバー。GitHub の Org 連携の組織では、GitHub の Org の owner がこの役割を外で担う（D-82） |
| 外部のグループ | 組織に連携する、IdP の側のまとまり。Workspace のドメインと GitHub の Org（D-78、D-80） |

- 「組織」は PeppeSteak の概念だけに使い、GitHub の側は「GitHub の Org」、開発チームの Org は「Pepper-Steak の GitHub の Org」と書く。
- 「組織の管理者」は「管理 UI」「管理 VM」と紛れないよう、「管理者」と略さない。
- この表は実装前の境界案で、ユースケースと不変条件を整理した段階で確定する。
- 同じコンテキストの中でも、同じトランザクションで守る不変条件がなければ別の集約にする。
- Operation は application が永続化する処理の記録として扱い、業務上の状態とは区別する。
- domain は記録しない。application は注入した `*slog.Logger` を使い、監査の記録は port を通して保存する（D-76）。
- Proxmox の VMID、Caddy の route ID などは adapter の側で対応を保持する。
- 外部の認証の結果は、adapter が外部 ID の Value Object に変換して渡す。User と外部 ID の紐付けは「登録されたアカウントだけがログインできる」という業務の規則なので、identity の domain で守る（D-59）。Workspace のドメインと GitHub の Org の確かめ方は IdP に固有なので、adapter が外部のグループの Value Object と所属を確かめた時刻に変換して渡す。domain は組織と外部のグループの対応と、所属の経路ごとの有効性を守り、IdP を知らない（D-78、D-80）。組織の承認は identity だけを変える。貸出は lending が作り、借り手が承認済みかを identity の公開した契約で確かめる。
- 集約どうしは型付きの ID で参照する。別のコンテキストの Entity を埋め込んだり、別のコンテキストの repository を直接操作したりしない。
- UserID、InvitationID、OrganizationID、LendingID、InstanceID、HostID、ReservationID、EndpointID、OperationID は取り違えられない型にする。PublicName は正規化した名前そのものを ID とする。
- 借り手は、UserID か OrganizationID のどちらか一方を持つ型で表し、貸出・割当台帳・Instance はこの型で借り手を参照する。
- UserID と OrganizationID は、種別の接頭辞と乱数から作り、2つを通して一意にする。API のパスは借り手を ID だけで指すので、重なると借り手が1つに決まらない（[ADR](../adr/2026-11-20-borrower-scoped-api.md)）。
- 資源量、割当上限、期限、公開名、ポート、IP アドレスは Value Object とし、単位・範囲・正規化を生成時に検証する。

## 各層の責任

```text
backend/
  cmd/PeppeSteak/main.go            # composition root
  internal/
    domain/<context>/               # 集約、不変条件、domain event、保存の契約
    application/<context>/          # ユースケース、認可、DTO、外部操作の port
    application/processmanager/     # 複数段階の処理の永続化と調整
    infrastructure/<context>/       # DB・外部 API・認証・時刻・鍵解析の adapter
    presentation/<context>/         # HTTP handler、入出力の DTO

frontend/
  main.ts                           # composition root
  src/
    domain/<context>/               # 画面に必要な意味・値・状態
    application/<context>/          # 画面のユースケース、API の port、DTO
    infrastructure/<context>/       # HTTP・ブラウザの adapter、通信 DTO の変換
    presentation/<context>/         # UI、フォーム、操作イベント

e2e/
  tests/*.spec.ts                   # 利用者の受入シナリオ
  fixtures/                         # 公開 API を使うテストデータの準備
```

- 依存の方向は `presentation → application → domain` とし、`infrastructure` は application と domain に依存して port を実装する。
- composition root が具体的な adapter を注入する。domain と application から infrastructure を import しない。
- presentation は application の DTO とユースケースだけを使う。
- HTTP の DTO、DB の行、domain の Entity を1つの型で兼用しない。
- 別のコンテキストを使うときは、application が公開する契約かイベントを通す。
- process manager は公開されたユースケースを呼び、調整先の集約の内部を変更しない。

## 集約と不変条件

| 対象 | 守る不変条件 |
| --- | --- |
| Lending | 一時停止・終了処理中・終了・期限切れの貸出では、新しい作成・起動・公開を受け付けない。一時停止と再開は貸し手だけが行える（D-68）。借り手ごとに同時に有効な貸出は1つ（D-10） |
| AllocationLedger | 作成中の予約を含めて、借り手の上限と提供ホストの容量を超えない。同じ IP の予約・使用が重複しない。予備の IP は持ち主の貸出にだけ割り当て、新しい予約では予備を優先する。予備と使用中の IP の合計は貸出の VM 数の上限を超えない。Proxmox 上に残っている VM の IP は、削除の確認まで冷却・空きに移さない（D-46）。冷却期間が終わるまで他の貸出へ割り当てない |
| Host | 保守中の提供ホストと、データセンターの Firewall が有効と確かめられていない提供ホストを、新しい VM の配置先の候補に出さない（D-49、D-62） |
| Instance | 定義した状態遷移だけを許す。操作先は登録された提供ホストに限る。ホスト鍵は初回起動待ちの間に1回だけ記録できる。希望する状態は、借り手が最後に選んだ起動・停止を表す（D-47） |
| PublicName | 予約名を使わない。使用中・保留・冷却中の名前を他の貸出へ渡さない。保留中の名前も貸出の公開名の上限に数える |
| Endpoint | 自分の Instance と許可したポートだけを公開する。自分の貸出が保持する公開名だけを使う |
| User の SSH 公開鍵 | Ed25519 に限る。fingerprint はすべての利用者の間で一意 |
| User の外部 ID | 発行元と主体の組で識別する。すべての User の間で一意。1人の User は複数を持てる（D-59） |
| Invitation | 一度だけ使え、期限を過ぎたら使えない。招待先の User と役割は発行時に決まる（D-58） |
| Organization | 招待制の組織は、承認されるまで貸出と招待を持たない。申請は30日で取り下げになる。組織の管理者は1人以上で、組織を作れるメンバーに限り、最後の組織の管理者は抜けられない。GitHub の Org 連携の組織は組織の管理者を持たず、新しい招待を受け付けず、招待制の組織に戻らない。所属の有効性は経路ごとに、確かめた時刻と現在時刻から判定する（招待は外されるまで、GitHub の Org は確かめてから24時間、Workspace のドメインは最後のログインから7日）。除外した人を Workspace のドメインの経路で加えない（D-78〜D-80、D-82） |
| 組織と外部のグループの対応 | 1つの GitHub の Org と、「Workspace 全体」にした1つのドメインは、それぞれ1つの組織にだけ連携する。集約をまたぐので、管理 DB の一意制約で守る |

- 不正な値と遷移は、コンストラクタと業務の振る舞いで拒否する。setter の組み合わせに業務規則を任せない。
- 対象単位の権限確認は application で行い、貸出の状態などの業務条件は集約が守る。
- 入力 DTO の検証だけで貸出の可否を決めない。
- SSH 公開鍵の文字列の解析は外部パッケージを使うため infrastructure で行う。domain は解析済みの値（種別と鍵データ）を受け取り、種別を守る。fingerprint は鍵データから計算し、一意性は Repository の一意制約で守る。
- 期限の判定に使う現在時刻は、時計の port から受け取る。domain でグローバルな時刻を読まない。
- IP と公開名を、いつからいつまでどの借り手が使ったかを、後から引けるよう履歴に残す（D-67）。

## 同時操作と外部 API

- 1つの集約の変更は1つのトランザクションで行い、バージョンの検査か DB の競合制御で取り違えを検出する。
- 借り手の上限・提供ホストの容量・IP は、割当台帳という1つの集約で検査して予約する（D-18）。台帳はシステム全体で1つなので、予約は直列になる。
- 台帳の版が保存時に変わっていたら、読み直して検査をやり直す。上限の読み取りと予約の保存を別々に行わない。
- VMID は予約に含めない。Proxmox の採番に任せ、二重作成は VM の tags に付けた Operation ID で防ぐ。
- 公開名は名前を ID とする集約なので、同じ名前の作成は主キーの重複として検出できる。
- VM の作成・公開・終了は、複数の外部製品にまたがる長い処理として process manager で調整する。
- 外部 API を待つ間に DB のトランザクションを持ち続けない。
- 業務上の変更と Operation の登録は同じトランザクションで行い、保存した処理から外部の操作を進める。
- イベント配送を導入するときは、outbox と冪等な受信処理を合わせて用意する。

処理の進め方:

- 依頼キー、実行段階、外部タスク ID、結果を保存する。
- タイムアウトした後は、外部の状態を照合してから再実行する。
- 希望する状態と、観測した状態・取得時刻を分ける。
- 再試行の直前に、貸出の状態と権限を確認し直す。
- 公開の解除、DNS の削除、VM の停止、IP と公開名の冷却、ディスクの削除、容量の解放は、それぞれ別に追跡する。

## Frontend と E2E

- Frontend も4層に分け、入力値と画面の状態の意味を domain に置く。
- 用語は Backend と揃えるが、表示用のモデルは独立して定義する。
- 認可・上限・期限の最終判定は Backend が行う。
- E2E は「借り手が自分の VM を起動する」のような業務上の振る舞いを、UI と公開 API で検証する。製品の内部を import して準備しない。
- 検証の分担:
  - domain の不変条件 → domain のテスト
  - 認可・予約の競合・冪等性 → application のテスト
  - 外部製品との変換 → adapter のテスト

## 自動検査とレビュー

`pnpm run check` には次の検査が含まれる。設定の方針は [開発ツール](../tooling.md)。

- Biome による TypeScript の lint。
- dependency-cruiser による Frontend と E2E の依存方向の検査。
- golangci-lint の depguard による Go の層の依存方向と、コンテキスト間の依存の検査。
- TypeScript と Go の型検査・ビルド。

静的な検査で見つけられないものはレビューで確認する。

- domain・application での `fetch`、DOM、グローバルな時刻、環境変数の参照
- 集約の境界、不変条件、認可、容量予約の正しさ

新しいコンテキストを追加するときは、資料と依存規則を同時に更新する。
