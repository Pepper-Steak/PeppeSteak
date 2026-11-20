# Fixtures

E2E は実行入口の開発ログインで、専用 DB の貸し手 `dev-owner` と借り手 `dev-alice`・`dev-bob` を使う。
`session.ts` が、ログインと、管理 UI と同じオリジンからの要求になるヘッダーを用意する。
鍵と貸出の作成・確認・削除は公開 API で行い、Backend の repository や Frontend の内部型を import しない。
実機・個人用 VM をテストデータとして扱わない。
