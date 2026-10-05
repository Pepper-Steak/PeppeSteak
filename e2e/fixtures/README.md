# Fixtures

専用の借り手・貸出上限・VM・Endpoint を公開 API で用意し、シナリオ終了後に回収する。
Backend の repository や Frontend の内部型を import しない。
接続先とアカウントは環境変数から受け取り、認証状態は Git の対象外に保存する。
実機・個人用 VM をテストデータとして扱わない。
