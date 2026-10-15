# E2E

`tests/` に `*.spec.ts`、共通のログイン・データ準備は `fixtures/` に置く。
シナリオ名と期待値は [PRD](../docs/PRD.md)・[DDD 方針](../docs/architecture/ddd.md)の用語に揃える。
テストは管理 UI と公開 API を操作し、Frontend/Backend の内部コードを import しない。

`pnpm --filter @peppesteak/e2e install:browsers` で Chromium を用意する。
アプリケーションと専用のテストデータを用意した後、ルートで `pnpm run test:e2e` を実行する。
接続先・テスト用アカウントは、契約の確定後に環境変数と fixture で受け取る。
認証状態は `playwright/.auth/` に保存し、Git に登録しない。

現時点では実行可能な spec はない。テストコマンドは spec がない場合に失敗する。
`pnpm run check` は E2E の型・lint・依存方向まで確認し、製品の受入検証は含めない。
最初の spec と同時に CI に実行環境を追加し、`pnpm run test:e2e` を必須にする。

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
