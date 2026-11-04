# Fixtures

現在の SSH 鍵 E2E は実行入口の開発ログインで専用 DB の借り手 `dev-alice` と `dev-bob` を使う。
鍵の作成・確認・削除は公開 API で行い、Backend の repository や Frontend の内部型を import しない。
実機・個人用 VM をテストデータとして扱わない。
