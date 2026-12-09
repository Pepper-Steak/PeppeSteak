# E2E

`tests/` に `*.spec.ts`、共通のログイン・データ準備は `fixtures/` に置く。
シナリオ名と期待値は [PRD](../docs/PRD.md) の用語に揃える。
テストは実行入口が起動したプロセスの公開 API を操作し、Frontend/Backend の内部コードを import しない。

ルートで `pnpm run test:e2e` を実行すると、先にフロントエンドをビルドして Backend に埋め込み（`backend/internal/presentation/console/web/dist` を上書きする）、続けて Backend をビルドして一時 DB・空きポートで起動し、終了後にプロセスとデータを片付ける。
開発ログインは loopback のテストプロセスだけで有効にし、ログイン後は公開 API に送る Cookie をテスト内で保持する。
API クライアントだけを使うテストではブラウザーは不要です。画面操作を含むテストでは Chromium を使うため、初回実行前に `pnpm --filter @peppesteak/e2e exec playwright install chromium` でインストールしてください。
開発用の利用者はテスト間で共有するため、Playwright は 1 worker で直列実行する。

実装済みの SSH 鍵操作では、開発ユーザーのログイン、登録、一覧、他ユーザーからの不可視・削除拒否、所有者による削除までを確認する。
VM・公開・Operation など未実装の操作はこの E2E の対象に含めない。
`pnpm run check` は E2E の型・lint・依存方向まで確認し、実プロセスでの受入検証は `pnpm run test:e2e` で行う。

初期に検証する流れ（括弧内は [PRD](../docs/PRD.md) の完成条件）:

- 登録されたアカウントだけがログインできる（AC-01）。
- 借り手 A の VM・Endpoint・Operation を B が閲覧・操作できない（AC-06）。
- 同時作成でも貸出上限と提供ホスト容量を超えない（AC-03）。
- VM の作成・接続・起動停止、Web 公開・解除を通す（AC-02、AC-04、AC-05）。
- 期限到来と手動の終了で、操作・接続・公開が止まり、古い処理を再試行しても復活しない（AC-10、AC-11）。
- 外部 API の途中失敗から二重作成せず再開する（AC-13）。
- 管理サービス再起動後に進捗と設定が復元される（AC-14）。

踏み台・Firewall・自宅の外からの到達性など、UI と API だけでは確かめられない条件は実機の検証手順で確認する。

実機を使うシナリオは専用 VM・借り手・公開名に限定する。

## 画面のスクリーンショット

`pnpm run test:visual` は、画面の状態ごとのスクリーンショットを `e2e/visual-results/` に撮る。Backend は起動しない。画面を静的に配信し、`/api/v1/` への要求を `api/openapi.yaml` の契約から作った応答に差し替える。実プロセスを通す上の E2E とは別に、見た目の確認だけを速く繰り返すためのもの。

- `visual/scenarios.ts`: 撮る画面と状態。`screen` は [画面ごとの仕様](../docs/architecture/screens.md) の見出し（「借り手/ホーム」）、`states` は同じ資料の `設定名: 値` に合わせる。応答は状態に合わせて `overrides` で operationId ごとに差し替える（空・失敗・読み込み中・期限が近いなど）。
- `visual/openapi-mock.ts`: 契約から応答を作る。新しい API を呼ぶ画面は、定義を足さなくても既定の応答で描ける。値は仮のもの（`サンプル`、数値は 1）なので、見た目の確認に足りなければ `overrides` で書く。
- `visual-results/report.md`: `screens.md` の状態のうち、撮れたものと撮れていないものの一覧。ルートが無い画面、「準備中」のままの画面、API の呼び出しが終わらない画面、契約に無い API 呼び出しも書く。

画面を足したら、`scenarios.ts` に状態を足し、`report.md` に抜けが残らないことを確かめる。PR では CI（`.github/workflows/visual.yml`）が同じものを撮り、要約と画像を Artifact に残す。
