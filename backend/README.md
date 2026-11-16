# Backend 開発ガイド

## はじめに

環境の準備は[セットアップ手順](../docs/setup.md)を確認してください。Go の依存関係は `backend/go.mod` で管理します。

## 機能を追加するとき

基本の流れは「API の約束を決める → 必要な層に処理を書く → 部品をつないでテストする → 整形・全体確認する」です。

### 1. API の約束を決める

[API 定義](../api/openapi.yaml)に、URL・送る値・返す値を書きます。

### 2. 層ごとに処理を書く

それぞれの層には、次の役割があります。

| 層             | 保存場所                            | 役割                                                      |
| -------------- | ----------------------------------- | --------------------------------------------------------- |
| domain         | `internal/domain/<context>`         | 正しい値や状態の変化など、業務ルールを守る                |
| application    | `internal/application/<context>`    | 処理の手順や利用者の権限を確認する                        |
| infrastructure | `internal/infrastructure/<context>` | データベースや外部サービスとやり取りする                  |
| presentation   | `internal/presentation/<context>`   | HTTP の入力を受け取り、application を呼び出して結果を返す |

### 3. 部品をつないでテストを書く

`cmd/PeppeSteak` で必要な部品をつなぎ、各層のテストを追加します。

#### 例：SSH 公開鍵を登録する

`POST /ssh-keys` に名前と公開鍵を送ると、登録した鍵が返ります。処理は次の順に進みます。

1. **HTTP を受け取る** — [identity/handler.go](internal/presentation/identity/handler.go) がログイン中の利用者とリクエスト内容を受け取り、application に渡します。
2. **登録の手順を進める** — [identity/service.go](internal/application/identity/service.go) が次の処理を順番に進めます。
   - **公開鍵を解析する** — [identity/sshkeyparser.go](internal/infrastructure/identity/sshkeyparser.go) が OpenSSH 形式の文字列を読み取り、ドメインで扱える公開鍵にします。
   - **利用者と登録ルールを確かめる** — service がログイン中の利用者を読み込み、登録を依頼します。[identity/sshpublickey.go](internal/domain/identity/sshpublickey.go) と [identity/user.go](internal/domain/identity/user.go) が鍵の種類や名前、重複を確かめます。
   - **データを保存する** — [identity/repository.go](internal/infrastructure/identity/repository.go) が利用者と公開鍵を SQLite に保存します。
3. **部品をつなぐ** — [wire.go](cmd/PeppeSteak/wire.go) が repository や service などを作り、handler から使えるようにします。保存に成功すると handler が `201` の応答に変換します。

動きを追うときは、[domain のテスト](internal/domain/identity/user_test.go)、[application のテスト](internal/application/identity/service_test.go)、[infrastructure のテスト](internal/infrastructure/identity/repository_test.go)も参考になります。層の考え方は[DDD の説明](../docs/architecture/ddd.md)、実装上の注意点は[バックエンドの実装手順](AGENTS.md)を参照してください。

### 4. 整形して全体を確認する

変更を送る前に、リポジトリのルートで整形・チェックし、差分を確認します。

```sh
# 対象ファイルを自動整形する（ファイルが書き換わります）
pnpm run format

# lint・型検査・Backend のテストなどをまとめて確認する
pnpm run check

# 整形後の差分を確認する
git diff
```

`pnpm run check` には `golangci-lint` が必要です。エラーが出た場合は内容を直して、もう一度実行します。

## よく使うコマンド

以下はリポジトリのルートで実行します。

```sh
# Go のテストを実行する
make -C backend test

# 生成物・lint・テストをまとめて確認する
make -C backend check

# API 定義や Ent の schema を変えたときにコードを生成する
make -C backend generate
pnpm run generate:api

# Backend を起動する
make -C backend run
```

`*.gen.go` などの生成ファイルは直接編集せず、元の API 定義や schema を変更して生成し直します。`make -C backend check` には `golangci-lint` が必要です。
