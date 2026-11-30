# フロントエンド

状態: 設計たたき台

貸し手と借り手のための管理画面。処理の進み具合と、失敗した箇所が分かることを優先する。
UI は React と Vite で作る（[ADR](../adr/2026-11-20-frontend-react-vite.md)、#23）。層の配置は [DDD と依存関係](ddd.md) に従い、`main.ts` は依存の組み立てだけを行う。
ビルド結果は Backend のバイナリに埋め込み、API と同じ版で配る（D-52）。

詳しい決まりは [UI の決まり](ui-guidelines.md)、画面ごとの状態と API は [画面ごとの仕様](screens.md) に置く。

## 画面

| 画面                | 内容                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   |
| ------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 紹介                | `iaas.tukushityann.net` のトップ。製品の紹介と、右上のログインボタン。静的な内容だけを置く                                                                                                                                                                                                                                                                                                                                                                                             |
| ログイン            | Google と GitHub でのログイン（D-77）。登録のないアカウントと、組織から除外されたアカウント（D-78）には理由を表示する。以降の画面は `/console/` 以下                                                                                                                                                                                                                                                                                                                                   |
| 招待の受け入れ      | 招待リンクを開いた人が IdP でログインし、アカウントを紐付ける。組織への招待なら、その組織に加わる。期限切れ・使用済みのリンクには理由を表示する（D-58）                                                                                                                                                                                                                                                                                                                                |
| 持ち主の切り替え    | 画面の左上で、個人と所属する組織を切り替える。ホーム・VM・公開サービス・操作履歴は、選んだ持ち主のものだけを表示する。最後に選んだ持ち主を覚える                                                                                                                                                                                                                                                                                                                                       |
| 借り手のホーム      | 選んだ持ち主の上限と使用量、貸出の期限、VM、処理中の操作、一時停止中であること（D-68）。延長は製品の外で貸し手に連絡するよう案内する（[ADR](../adr/2026-11-19-lender-management-api.md)）                                                                                                                                                                                                                                                                                              |
| SSH 公開鍵          | Ed25519 公開鍵の登録・削除、fingerprint の表示                                                                                                                                                                                                                                                                                                                                                                                                                                         |
| VM 一覧・作成・詳細 | テンプレートとサイズの選択、起動・停止・削除、鍵の照会のオン・オフ（D-81）、接続案内、関連する公開サービス                                                                                                                                                                                                                                                                                                                                                                             |
| 組織                | 招待制の組織の申請（名前・目的・Google のアカウントの扱いの希望）と取り下げ、申請の状態、メンバーの一覧と所属の経路。組織の管理者は、招待リンクの発行、GitHub のユーザー名での追加、メンバーを外すことと除外、組織の管理者の指名を行う（D-79、D-82）                                                                                                                                                                                                                                   |
| 公開サービス        | 公開名・対象 VM・ポートの登録と解除、保留中の公開名、確認結果。ポートは借り手が入力する。VM の中で動くポートは検出しない                                                                                                                                                                                                                                                                                                                                                               |
| 操作履歴            | 依頼者、対象、段階、失敗箇所、再試行。貸し手は、すべての借り手と Worker の操作を貸出・状態・種類で絞り込んで見て、再試行できる                                                                                                                                                                                                                                                                                                                                                         |
| 貸し手の管理        | 個人の借り手の招待、組織の申請の承認（上限・期限・Google のアカウントの扱い・組織を作れるか）と却下、GitHub の Org 連携の組織の作成と、招待制の組織からの変更（外れる人の確認、D-80）、組織ごとの人数とメンバー、組織の管理者の指名と解除、貸出の一時停止と再開（D-68）、紐付いたアカウント（IdP の表示名）の確認と解除、上限と期限の変更、提供ホストの貸出容量・割当・状態と保守中（D-49）の切り替え、テンプレートの登録と有効・無効。サイズは固定の定義で、画面から管理しない（#22） |
| 要対応              | 貸し手向け。再試行で直らない処理、証明書を取得できない公開、照合で直せないずれ、接続できない提供ホスト、データセンターの Firewall が無効な提供ホスト、使用率が80%を超えたストレージ、Worker の停止、期限の近い秘密情報、組織の申請、GitHub の Org の同期の失敗と連携の切断、組織の管理者がいない組織（D-50、D-55、D-62、D-65、D-79、D-80、D-82）                                                                                                                                       |
| 貸出の終了          | 失われる接続と公開、終了処理の進み具合、残るディスクとその削除                                                                                                                                                                                                                                                                                                                                                                                                                         |
| 利用案内            | 接続方法、貸出条件、外向きの接続と VM の鍵の照会を記録していることと、記録する内容と保存期間（D-67、D-75、D-81）、管理用の VM を夜間に再起動しうること（D-86）、「利用料金：メンバーに昼飯1回おごり」                                                                                                                                                                                                                                                                                  |

公開中の VM を停止するときは、影響する公開サービスを表示する。
組織の申請の承認は、1つのフォームから承認と貸出の作成を続けて送る。貸出の作成が失敗したら、承認済みで貸出のない組織として表示し、貸出を付け直せるようにする。
貸出の期限が近いときは、借り手のホームで知らせる。期限前の通知の方法は #26。

## 実装の方針

### 構成

- React と Vite で、TSX を使った静的な SPA にする。`/console/` 以下を履歴で切り替え、Go の Backend は `/console/` 以下の未知のパスに `index.html` を返す。
- ビルド結果は Backend のバイナリに埋め込む（D-52）。開発中は Vite の開発サーバーから `/api` と `/dev` を Backend へ転送する。Backend の `Origin` の照合（[管理 UI 向け API](api.md)）は、開発用のオリジンを設定で許す。
- ビルドの出力先は `backend/internal/presentation/console/web/dist`（Git の管理外）で、Backend が `go:embed` で取り込む。未ビルドでも Go のビルドとテストは通る。ビルドは `pnpm run build`（フロントエンド、Backend の順）。
- `/console/` 以下は、存在するファイルをそのまま返し、存在しないパスには `index.html` を 200 で返す。ただし `assets/` 以下は、ハッシュ付きの bundle に HTML を返すと MIME の誤りで原因が分かりにくくなるため、404 にする。ディレクトリは一覧しない。`/api/v1/` とは別に扱い、API の 404 は Problem のまま返す。
- 未ビルドの Backend は、`/console/` 以下に 503 と、`pnpm run build:frontend` を促す文面を返し、起動時に警告を記録する。
- `/console/` の応答には、同一オリジンだけを許す `Content-Security-Policy`、`nosniff`、`Referrer-Policy: same-origin` を付ける。`assets/` は `immutable` で長期にキャッシュし、`index.html` などは `no-cache` にする。
- 開発の手順: `backend/` で `go run ./cmd/PeppeSteak -dev-auth -allowed-origin http://127.0.0.1:5173` を起動し、`pnpm --filter @peppesteak/frontend dev` を起動して `http://127.0.0.1:5173/console/` を開き、開発者ツールのコンソールで `await fetch("/dev/login/dev-alice", { method: "POST" })` を実行してログインする。Backend の `/dev/` は IP ホストの直接の要求だけを受けるため、`localhost` ではなく `127.0.0.1` を使う。
- 主な依存。版は導入時に公式の最新安定版を確かめて固定し、[開発ツール](../tooling.md) を更新する。導入済みの版は `frontend/package.json` を正とする。
  - React、React DOM、React Router（library mode）
  - TanStack Query（取得と polling、再取得）
  - openapi-fetch（`schema.gen.ts` の型を使う HTTP クライアント）
  - アイコン: lucide-react（線の太さ 1.8）
  - 開発・テスト: Vitest、Testing Library、happy-dom、MSW
  - 導入済み（2026-11-23）: React、React DOM、React Router、Vite、Vitest、Testing Library、happy-dom、lucide-react。TanStack Query、openapi-fetch、MSW は API の土台で入れる。
- フォームのライブラリ、CSS フレームワーク（Tailwind など）、UI 部品集（MUI など）は入れない。部品はデザインシステムから作る。

### 層とコンテキスト

[DDD と依存関係](ddd.md) の4層を、identity・lending・compute・publication の4コンテキストに分ける。

| コンテキスト  | 主な画面                                                     |
| ------------- | ------------------------------------------------------------ |
| `identity`    | ログイン、招待の受け入れ、接続の鍵、組織、持ち主の切り替え   |
| `lending`     | 借り手のホームの上限と期限、貸し手の借り手・登録・貸出の終了 |
| `compute`     | VM の一覧・作成・詳細、提供ホスト、テンプレート              |
| `publication` | Web で公開                                                   |

- 借り手の操作履歴と貸し手の処理履歴・要対応は、持ち主や貸出で操作を探す画面として `presentation/lending/` に置く。Operation は処理を担当する各コンテキストの application が永続化する記録とし、画面は公開された application の照会・再試行の契約を使う（[DDD と依存関係](ddd.md)、[Operation の ADR](../adr/2026-11-20-operation-contract.md)）。
- `domain`: 画面の状態と値の意味。例: 期限の段階（通常・7 日以内・1 日以内）、公開名の形式、状態の丸の種類。相対時間の表記は見た目の決まりなので、共通部品の `DateTime` が持つ。時刻は引数で受け取り、`Date.now()` を直接呼ばない。
- `application`: ユースケースと port。例: 「VM を作成する」「公開を解除して元に戻す」。`Idempotency-Key` の生成と時刻は port で受け取る。
- `infrastructure`: openapi-fetch での呼び出し、通信 DTO と application の DTO の変換、`crypto.randomUUID`・時計・クリップボードの adapter。
- `presentation`: 画面、部品、TanStack Query のフック、ルーティング。application のユースケースと DTO だけを使う。
- デザインシステムの部品は `presentation/ui/` に置く。業務の意味を持たない見た目の部品だけを置き、業務ルールを入れない。`presentation/ui/` からほかのフォルダーを読み込むと、dependency-cruiser の `ui-stays-generic` で落ちる。
- `presentation/app/` は起動とルーティング、`presentation/catalog/` は開発サーバーだけで出す部品の一覧（`/console/_ui`）。
- `main.ts` は adapter を組み立てて注入し、React を起動するだけにする。

### コンテナとプレゼンテーショナル部品

画面はコンテナ・プレゼンテーションパターンで分ける（[ADR](../adr/2026-11-24-frontend-container-presentational.md)）。

```text
presentation/<コンテキスト>/<画面>/
  <画面>Container.tsx               # コンテナ。ルートに登録する
  use<対象>.ts                      # TanStack Query のフック（コンテナだけが使う）
  <画面>Presentational.tsx          # プレゼンテーショナル部品。props だけから描く
  <部分>Presentational.tsx          # 画面の中のプレゼンテーショナル部品（一覧の行、フォームなど）
  <画面>.css                        # @layer screens の配置
  <画面>-presentational.test.tsx    # プレゼンテーショナル部品のテスト（screens.md の状態ごと）
  <画面>-container.test.tsx         # コンテナのテスト（MSW）
```

| 役割                     | 担当すること                                                                                                                                                                                                                  | しないこと                                                                               |
| ------------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- |
| コンテナ                 | フックでの取得と polling、application のユースケースの呼び出し、URL の引数と画面の移動、持ち主の選択、エラーの `code` から表示の状態への変換、application の DTO から表示の props への変換、プレゼンテーショナル部品を1つ描く | マークアップ（`presentation/ui/` の部品を並べること）、CSS、文言の組み立て               |
| プレゼンテーショナル部品 | props から `presentation/ui/` の部品で描く。操作は `onSubmit`・`onRetry` などのコールバックで返す。開閉・入力途中の値など、その部品の中で閉じる状態だけを持つ                                                                 | 取得、ユースケース、Router（`react-router`）、TanStack Query、コンテナとフックの読み込み |
- プレゼンテーショナル部品の props は、画面の状態を判別できる union にする（例: `{ state: "loading" } | { state: "empty" } | { state: "failed"; onRetry } | { state: "ready"; keys }`）。[画面ごとの仕様](screens.md) の `設定名: 値` と1対1にそろえ、ありえない組み合わせを型で作れないようにする。
- 期限の段階のような業務の意味は domain の値で受け取り、プレゼンテーショナル部品で計算しない。時刻は props で受け取り、`Date.now()` を呼ばない。
- 画面の移動は `ButtonLink`・`PageHeader` の `back` などの共通部品で行う。移動先の組み立てや、操作の後の移動はコンテナが行う。
- プレゼンテーショナル部品の制約は dependency-cruiser の `presentational-uses-props-only` で検査する（`*Presentational.tsx` から application、`react-router`、`@tanstack/react-query`、`openapi-fetch`、コンテナ、`use*.ts` を読み込むと落ちる）。
- コンテナは薄く保つ。条件分岐が増えたら、変換を同じフォルダーの純粋な関数（`to<画面>Props.ts` など）に出し、Vitest で確かめる。

### 見た目

部品とトークンの使い方は [`frontend/src/presentation/ui/README.md`](../../frontend/src/presentation/ui/README.md) にまとめた。要点は次のとおり。

- 値の正本は `frontend/src/presentation/ui/tokens/tokens.json`。`pnpm run generate:tokens` で CSS の変数（`tokens.gen.css`）と TypeScript の名前（`tokens.gen.ts`）を作る。デザインシステム（claude.ai）は見本で、値を変えるときはリポジトリを先に直し、デザインシステムを合わせる。
- 色は「基本の色 → 役割 → 部品の中の変数」の3段。画面と部品は役割の名前（`--ink`、`--accent` など）だけを使う。色を変えるときは `tokens.json` だけを直す。テーマは `[data-theme]` で切り替えられる形にしてある（今は light だけ）。
- 文字と地のコントラストは `tokens.json` の組ごとに生成のときに計算し、足りなければ失敗する。
- 部品は `presentation/ui/<部品>/` の React の部品（AppShell・NavRail、PageHeader、Section・Card・CardRow、Stack・Row、Heading・Text、Button・ButtonLink、StatusPill、Stepper、UsageBar、DateTime、Field・TextInput・Textarea・Select、ChoiceGroup、Switch、Notice、ConfirmPanel、InfoTip・Term、DataTable、ListState、Icon）。
- CSS は `ps-` で始まるクラスを CSS のカスケードレイヤー（`tokens, base, ui, screens`）に書き、部品のファイルから読み込む。画面の配置は `@layer screens` に書く。CSS Modules は、Biome と TypeScript の厳しい設定（`useLiteralKeys` と `noPropertyAccessFromIndexSignature` など）と両立しないため使わない。
- 値の直書き（色コード、`@media` 以外の px）、基本の色の直接参照、画面での `style` 属性は `pnpm run lint:design` で落ちる。
- アイコンは Lucide（線の太さ 1.8、18px・文中は 16px）。意味の対応は [UI の決まり](ui-guidelines.md#アイコン)。
- 文字は IBM Plex Sans JP と IBM Plex Mono を指定しているが、まだ読み込んでいない（入っていない環境では system-ui）。Backend に埋め込むため、外部の配信ではなく自前で置く方法を土台の作業で決める。

### 通信と状態

- 取得は TanStack Query で行い、キャッシュのキーはコンテキストと対象の ID で決める。
- 202 を返す操作は `Idempotency-Key` を付け、返った Operation を `getOperation` で polling する。間隔と打ち切りは画面ごとに決め、終わったら関係する一覧を取り直す。
- エラーは RFC 9457 の `code` で分け、文言は presentation の対応表で決める。入力の問題（`errors[]`）は該当する欄に出す。401 はログイン画面、403 と 404 はエラー画面へ送る。
- 持ち主（個人・組織）は URL ではなく画面の状態として持ち、選んだものをブラウザに覚える。API の対象の判定は Backend が行う。
- 「元に戻す」は、直前の操作が成功したことを確認してから 10 秒のあいだ出す（停止 → 起動、公開の解除 → 保留中の名前で登録し直す、期限の保存 → 元の期限で保存）。非同期の操作は、`getOperation` で `succeeded` を確認した時点から数える。逆の操作が競合などで失敗した場合は、最新の状態を取り直して理由を示す。

### テスト

- `domain` と `application` は Vitest で、時刻と port を差し替えて確かめる。
- 画面は Testing Library で、[画面ごとの仕様](screens.md) の状態（`設定名: 値`）ごとに、プレゼンテーショナル部品へ props を渡して表示を確かめる。これを受け入れ確認の項目にする。
- コンテナは MSW で、API の応答（成功・`code` ごとの失敗・202 と polling）から正しい状態の表示になることと、操作が正しいユースケースを呼ぶことを確かめる。状態の網羅はプレゼンテーショナル部品のテストで行い、コンテナでは繰り返さない。
- 利用の流れは既存の Playwright の E2E で確かめる。最初は SSH 鍵の登録から削除まで（Backend 実装済み）。

### 進め方

画面・Backend・実機を最後にまとめて接続しない（[チーム開発の進め方](../development-plan.md)）。次の順に、1本ずつ通す。

1. 土台: React・Vite・ルーティング・lint・型検査・依存方向の検査・ビルドと埋め込み（済）
2. デザインシステムの取り込みと部品（済: `presentation/ui/`）
3. API の土台（クライアント、エラー、`Idempotency-Key`、polling、MSW）
4. 枠（メニュー、見出し、持ち主の切り替え、エラー画面）
5. 接続の鍵（Backend 実装済み。最初の縦の1本）
6. 借り手のホーム・VM・操作履歴
7. Web で公開
8. 貸し手の画面
9. ログイン・招待の受け入れ
10. 組織（Backend の対応状況に合わせて接続）

API の契約が無い機能（最後の SSH 接続、招待リンクの一覧と取り消し）は、契約ができるまで画面に出さない。

## SSH 鍵と接続案内

- 鍵の登録欄では、対応形式が `ssh-ed25519` であることと、`.pub` ファイルの内容を貼ることを案内する。生成例は `ssh-keygen -t ed25519`。
- 鍵形式の最終判定は Backend が行う。
- 接続案内には次の内容を表示する。
  - 踏み台の公開名・外部ポート・共通アカウント名
  - VM の IP と SSH ユーザー（組織の VM ではメンバー全員で共有する1つのアカウント、D-81）
  - 鍵の照会がオフの VM では、後から入ったメンバーや登録し直した鍵を VM の中で足す必要があること
  - ProxyJump を使う `~/.ssh/config` の例。踏み台の `ChannelTimeout` で切られにくい設定は #21 の結果に合わせる
- 踏み台は宛先を IP の文字列で照合するので、VM の宛先は名前ではなく IP で案内する。
- 踏み台と VM のホスト鍵の fingerprint を表示し、初回接続時に照合できるようにする。VM の鍵は初回起動時に VM から受け取ったもの（D-16）。
- VM が照会結果に含まれる前は「接続準備中」と表示し、接続可能とは案内しない。ホスト鍵を受け取れていない VM は「ホスト鍵不明」と表示し、その場合の接続可否は #32 で決める。

## 状態の表示

- VM の稼働状態と Operation の進行は別の欄に出す。「停止中」と「起動処理中」は同時に成り立つ。
- VM は、作成から削除までの段階（作成中・初回起動待ち・利用可能・削除中）と電源の状態を別々に出す。作成が途中で止まった VM は作成中のまま残し、止まった理由は Operation の欄に出す。
- Web 公開は「名前の登録中 → 経路設定中 → 証明書の準備中 → 利用可能」と表示する。
  - 途中の表示は Operation の段階から決める。利用可能は、公開サービスの DNS・経路・TLS がすべて確認済みであることから決める。
  - 利用可能になる前にその名前を引いていた端末では、最大5分は名前が引けないことがあると添える（D-84）。
- 失敗したときは、完了した段階と失敗した段階を示し、入力の修正か再試行につなげる。
  - 再試行できるのは、再試行の上限に達した Operation と、入力の修正を待つ Operation。貸出の終了などで打ち切った Operation には、再試行を出さない。
  - 再試行は同じ Operation を止まった段階から再開するので、履歴の行は増えない。
- 操作履歴には、貸し手や他のメンバーが始めた Operation も出す。依頼者のいない行は、期限到来など製品が始めたものと表示する。
- 状態が取得できないときは「不明」と最終取得時刻を表示する。

## API との関係

- Frontend は PeppeSteak の Backend API だけを使う。契約は `api/openapi.yaml`、型は `src/infrastructure/api/schema.gen.ts`（生成物）、規約は [管理 UI 向け API](api.md)。
- 進捗は polling で取得する。必要になれば SSE などを検討する。
- 権限と上限は画面にも反映するが、最終的な判定は Backend が行う。
- 公開した Web アプリ自体の認証は、各アプリの責任とする。
- 利用案内で、公開名どうしは同じサイトとして扱われ、他の公開名のアプリから cookie を設定されうることを知らせる（D-17）。
