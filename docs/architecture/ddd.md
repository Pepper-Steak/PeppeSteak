# DDD と依存関係

更新日: 2026-10-15 / 状態: 開発の共通方針

Backend、Worker、Frontend、E2E の全体を DDD に沿って実装する。
[PRD](../PRD.md)にある貸出・利用・回収の意味をコードの中心に置き、技術製品の構造から業務モデルを決めない。
初期は一つの Backend と管理 DB を使うモジュラーモノリスとし、コンテキストの境界を package と公開契約で守る。

## ユビキタス言語とコンテキスト

| コンテキスト | 責任と用語 | 初期の集約候補 |
| --- | --- | --- |
| identity | Actor、貸し手、借り手、認証との対応、利用権限 | User |
| lending | 貸出、割当上限、容量予約、貸出終了、データ処置 | Lending、CapacityReservation |
| compute | 提供ホスト、貸出容量、Instance、テンプレート、希望状態、観測状態 | Host、Instance、IPAllocation |
| publication | Endpoint、公開名、許可ポート、公開、解除、DNS更新許可、DNS・経路・TLS の状態 | Endpoint。VMのAAAA更新許可の集約境界は別途具体化 |

これは実装前の境界案。ユースケースと不変条件を整理した段階で集約境界を確定する。
同じコンテキスト内でも、同じ transaction で守るべき不変条件がなければ別集約にする。
Operation は application の永続化した処理記録として扱い、業務上の状態と同一視しない。
認証プロバイダーの subject、Proxmox VMID、PowerDNS zone ID などは adapter で対応を保持する。

集約どうしは型付けした ID で参照する。別コンテキストの Entity を埋め込んだり、別コンテキストの repository を直接操作したりしない。
UserID、InstanceID、HostID、EndpointID、OperationID を取り違えない型にする。
資源量、割当上限、FQDN、ServicePort などは Value Object とし、単位・範囲・正規化を生成時に検証する。

## 各層の責任

既存ディレクトリを使い、層の下をコンテキストごとに分ける。

```text
backend/
  cmd/PeppeSteak/main.go             # composition root
  internal/
    domain/<context>/               # 集約、不変条件、domain event、保存契約
    application/<context>/          # ユースケース、認可、DTO、外部操作 port
    application/processmanager/     # 複数段階の処理を永続化して調整
    infrastructure/<context>/       # DB・外部 API・認証・時刻の adapter
    presentation/<context>/         # HTTP handler、入力・応答 DTO

frontend/
  main.ts                           # composition root
  src/
    domain/<context>/               # 画面に必要な意味・値・状態
    application/<context>/          # 画面のユースケース、API port、DTO
    infrastructure/<context>/       # HTTP・ブラウザ adapter、通信 DTO 変換
    presentation/<context>/         # UI、フォーム、操作イベント

e2e/
  tests/*.spec.ts                    # 利用者の受入シナリオ
  fixtures/                         # 公開 API を使うテストデータ準備
```

依存は `presentation → application → domain` とし、`infrastructure → application/domain` で port を実装する。
composition root が具体的な adapter を注入する。domain/application から infrastructure を import しない。
presentation は application の DTO とユースケースを使い、domain の内部や外部 adapter を直接使わない。
HTTP DTO、DB 行、domain の Entity を一つの struct/type として共用しない。

同じコンテキストの domain だけに依存することで、他コンテキストの内部構造の変更を持ち込まない。
別コンテキストを使う場合は、application の明示した公開契約またはイベントを通す。
process manager は公開ユースケースを呼び、調整先の集約内部を変更しない。
同一プロセスでも外部製品との接続では変換境界を置き、製品固有の型・エラー・状態を閉じ込める。

## 集約と不変条件

| 対象 | 守るべき不変条件の例 |
| --- | --- |
| 貸出 | 終了後に借り手が新たな作成・起動・公開を依頼できない |
| 容量予約 | 作成中の予約を含め、借り手の上限と提供ホスト容量を超えない |
| Instance | 定義した状態遷移だけを許可し、操作先が貸出対象の提供ホストに限定される |
| IPAllocation | 同じ IP の有効な予約・使用が重複せず、解放確認前に再割当しない |
| Endpoint | 所有する Instance と許可したポートだけを公開し、公開名を重複させない |
| DNS更新許可 | 更新主体に割り当てた名前のAAAAだけを更新し、失効後の更新を反映しない |
| SSH公開鍵 | Ed25519に限定し、fingerprintは全借り手で一意。別の借り手が登録済みの鍵を登録できない |

constructor と業務の振る舞いから不正な値・遷移を拒否し、setter の組み合わせに業務規則を任せない。
権限の対象単位の確認は application で行い、集約が現在の貸出状態などの業務条件を守る。
入力 DTO の検証だけで貸出可否を決めず、実行時の集約と予約を確認する。
資源量や ID のためだけに巨大な共通モデルを作らない。コンテキストで意味が違う値は別の型にする。

## 同時操作と外部 API

単一集約の変更は transaction で行い、バージョン検査または DB の競合制御で更新の取り違えを検出する。
借り手の上限と提供ホスト容量の予約は、同じ管理 DB transaction で両方を検査・記録する明示的な調整処理にする。
上限の読み取りと予約の保存を独立して行わない。

VM 作成・公開・回収は、複数の外部製品をまたぐ長い処理として process manager で調整する。
外部 API を待つ間に DB transaction を保持しない。
業務上の変更と Operation / event の登録は同一 transaction にし、永続化した処理から外部操作を進める。
イベントの配送を導入する際は outbox と冪等な受信処理を合わせて用意する。

- 依頼キーと実行段階、外部タスク ID、結果を保存する。
- タイムアウト後は外部状態を照合してから再実行する。
- 希望状態と観測状態・取得時刻を分ける。
- 再試行の実行直前に貸出状態と権限を再確認する。
- 回収・公開解除・データ削除・容量解放を別々に追跡する。
- データ削除を確認する前にディスク容量を再貸出しない。

## Frontend と E2E

Frontend にも4層を使い、入力値や画面上の状態の意味を domain に置く。
Backend と同じ用語を使いつつ、必要な表示モデルを独立して定義する。
画面側の検証は操作を助けるために行い、認可・容量上限・貸出終了の最終判定は Backend が行う。

E2E は「借り手が自分の VM を起動する」など業務上の振る舞いを公開 API と UI で検証する。
内部の repository や Entity を直接操作して準備しない。
domain の不変条件、application の認可・予約競合・冪等性、adapter の変換はそれぞれの層で検証する。

## 自動検査とレビュー

`pnpm run check` に次の検査を含める。

- Biome: 全ルール群を error。nursery と各 domain も有効。
- dependency-cruiser: Frontend の層の依存方向、domain 間の直接依存、循環・未解決 import、E2E と製品内部の依存を検出。
- golangci-lint / depguard: Go の層の依存方向、domain の外部技術依存、4コンテキスト間の domain の直接依存を検出。
- TypeScript と Go の型検査・ビルド可能性。

domain/application 内の `fetch`、DOM、グローバル時刻、環境変数参照など、import 以外の違反もレビューで確認する。
集約境界・不変条件・認可・容量予約の正しさは静的な依存検査だけでは証明できない。
新しいコンテキストを追加するときはドキュメントと依存規則を同時に更新し、負の検証も行う。
