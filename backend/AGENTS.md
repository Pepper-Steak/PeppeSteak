# Backend の実装手順（AI 向け）

全体の方針は `../AGENTS.md`、層と用語は `../docs/architecture/ddd.md`、API の規約は `../docs/architecture/api.md`。
**見本は identity の SSH 公開鍵**。新しい操作は同じ形で足す。迷ったら見本のファイルを先に読む。

## 操作を1つ追加する手順

1. **契約**: `../api/openapi.yaml` に path・schema・エラー応答を書く。`make generate` と `pnpm run generate:api`（ルート）を実行する。生成物 `*.gen.go`・`schema.gen.ts` は手で直さない。
2. **domain**（`internal/domain/<context>`）: 不変条件を Entity・Value Object・集約に書く。`NewXxx` で不正な値を拒否し、状態の変更は集約のメソッドにする。表形式のテストで正常と異常を書く。見本: `domain/identity/user.go`、`sshpublickey.go`。
3. **application**（`internal/application/<context>`）: ユースケースを書く。
   - 呼び出し元は `Principal` から取る。本文や URL の利用者 ID を使わない。
   - 他人の資源は `apperror.NotFound`（存在しない場合と同じ）にする。
   - 外部の仕組みは port（interface）にして、テストでは fake を使う。
   - DTO はプリミティブ型だけにする（presentation が domain を import できないため）。
   - 見本: `application/identity/service.go`、`service_test.go`。
4. **infrastructure**（`internal/infrastructure/<context>`）: port を実装する。Ent の型はここから出さない。schema を変えたら `make generate` し、`migrations/` に番号付きの SQL を足す（`TestMigrationsMatchEntSchema` が足し忘れを検出する。出力された SQL をそのまま使う）。Repository は実 SQLite でテストする。
5. **presentation**（`internal/presentation/<context>`）: 生成された型と application の DTO を変換するだけ。業務ルールを書かない。エラーは `return nil, err` で返せば `httpapi/problem.go` が problem+json にする。`httpapi/server.go` に転送メソッドを足す。
6. **組み立て**: `cmd/PeppeSteak/wire.go` で依存を渡す。`cmd/PeppeSteak/api_test.go` に、HTTP の入口からの否定側のテスト（401・403・404・409・422）を書く。

## 層の早見表

| 書きたいこと                                                             | 置く場所         |
| ------------------------------------------------------------------------ | ---------------- |
| 「この値は不正」「この状態からは遷移できない」                           | domain           |
| 「この人はこの対象を操作してよいか」「トランザクションの範囲」「再試行」 | application      |
| SQL、外部 API、鍵の解析、乱数、時計                                      | infrastructure   |
| JSON と DTO の変換、HTTP status                                          | presentation     |
| 依存の組み立て、フラグ、環境変数                                         | `cmd/PeppeSteak` |

## やってはいけないこと

- handler に業務ルールや認可を書く。
- 他人の資源に 403 を返す（存在を漏らす）。404 にする。
- presentation から domain を import する、domain・application から Ent・`net/http`・`os` を import する。
- `err` を `if err := ...; err != nil` の形で書く（`noinlineerr`）。`err` を宣言し直して shadow しない。
- lint を黙らせるために `//nolint` を足す。まずコードを直す。避けられない場合だけ、理由を書く。
- 外部 API の呼び出しを DB のトランザクションの中に置く。
- 生成物の手編集、適用済みの migration の書き換え。

## 確認

```sh
make -C backend generate   # 契約か Ent の schema を変えたとき
make -C backend check      # 生成物の差分、lint、テスト（golangci-lint 2.15.0 が必要）
```

テストは `-race` でも通す。開発用に起動するには `go run ./cmd/PeppeSteak -dev-auth -allowed-origin http://127.0.0.1:8080`。
