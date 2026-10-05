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

初期に検証する流れ:

- 借り手 A の VM・Endpoint・Operation を B が閲覧・操作できない。
- 同時作成でも貸出上限と提供ホスト容量を超えない。
- VM の作成・接続・起動停止、Web 公開・解除を通す。
- 外部 API の途中失敗から二重作成せず再開する。
- 貸出終了後は古い処理を再試行しても接続・公開が復活しない。
- 管理サービス再起動後に進捗と設定が復元される。

実機を使うシナリオは専用 VM・借り手・公開名に限定する。
