# 管理 UI 向け API

更新日: 2026-11-20

Frontend と Backend の契約。対象は管理 UI から使う API だけで、踏み台向けの照会専用入口とホスト鍵の受付口は含まない（[バックエンド](backend.md)）。
正本は [`api/openapi.yaml`](../../api/openapi.yaml)（D-90）。この資料は、そこに書けない規約と「なぜそうするか」を持つ。

## 契約から実装まで

```text
api/openapi.yaml ──┬─ oapi-codegen ─→ backend/internal/presentation/openapi/*.gen.go
   (手で書く)      └─ openapi-typescript → frontend/src/infrastructure/api/schema.gen.ts
```

- `*.gen.go` と `schema.gen.ts` は手で編集しない。契約を変えたら `make -C backend generate` と `pnpm run generate:api` を実行して一緒にコミットする。
- `make -C backend check` は生成し直して差分が出ないことを確かめる。契約だけ変えて生成を忘れると失敗する。
- `pnpm run lint:api` は Redocly で契約自体を検査する。
- 実装していない操作は、生成された `Unimplemented` が 501（`api.not_implemented`）を返す。契約を先に全部書き、実装を1本ずつ足せる。

## 規約

| 規約         | 内容                                                                                                                                                                                                                                                                            | なぜ                                                                                                                                                                                                                                                                                                                                    |
| ------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| パス         | `/api/v1/...`。貸し手だけが行う操作は `/api/v1/admin/...` に置き、貸し手でない利用者には 403 `auth.owner_required` を返す。貸し手と、借り手や組織の管理者の両方が行う操作（Operation の照会と再試行、組織のメンバーの管理）は共有のパスに置き、application が対象ごとに判定する | 管理 UI と同じオリジンに置き、セッション cookie をそのまま使う。貸し手だけの操作をまとめると、検査を1か所にできる。拒否は対象によらないので、403 でも資源の有無は漏れない。同じ操作を `/admin` にも置くと、パスと実装が2組になる（[Operation](../adr/2026-11-20-operation-contract.md)、[組織](../adr/2026-11-20-organization-api.md)） |
| JSON         | フィールドは camelCase。ID は中身を解釈しない文字列。時刻は RFC 3339                                                                                                                                                                                                            | Frontend が ID の形式に依存しないようにする                                                                                                                                                                                                                                                                                             |
| 認証         | `__Host-session` cookie（D-17）。全操作でログインが必要。存在しないパスも未ログインなら 401                                                                                                                                                                                     | 未ログインの相手に、どのパスがあるかを教えない                                                                                                                                                                                                                                                                                          |
| CSRF         | GET・HEAD・OPTIONS 以外は `Origin` が管理 UI と完全一致し、`Sec-Fetch-Site` が `same-origin` であること。違えば 403 `request.cross_origin`                                                                                                                                      | 借り手のアプリは同じサイトになるので `same-site` は拒否する（D-17）。middleware で一括して検査し、handler ごとの書き忘れをなくす                                                                                                                                                                                                        |
| 呼び出し元   | 対象の利用者は cookie のセッションから決め、リクエストの本文や URL の利用者 ID を信用しない                                                                                                                                                                                     | 他人になりすます入口を作らない                                                                                                                                                                                                                                                                                                          |
| 借り手       | 借り手の貸出の照会、VM・公開サービス・公開名・操作履歴の一覧、VM と公開サービスの作成は `/api/v1/borrowers/{borrowerId}/...`。`borrowerId` は `GET /me` の `borrowers[].id`。個別の VM・公開サービス・Operation は ID だけのパス                                                | 1人が個人と組織の貸出を両方使える（D-79）。どの貸出の上限から引くかを、要求が必ず指定する。個別の資源は ID から借り手が決まる（[ADR](../adr/2026-11-20-borrower-scoped-api.md)）                                                                                                                                                        |
| 他人の資源   | 存在しない場合と同じ **404** を返す（403 にしない）。本人でも所属が有効な組織でもない借り手は 404 `borrower.not_found`                                                                                                                                                          | 他人の ID が存在するかどうかを漏らさない。PRD の「ID を直接指定した操作も拒否」                                                                                                                                                                                                                                                         |
| エラー形式   | RFC 9457 `application/problem+json`。`code` と、入力の問題なら `errors[]`（`field`・`code`）                                                                                                                                                                                    | Frontend は `code` で表示を決める。HTTP status や文面に依存させない                                                                                                                                                                                                                                                                     |
| 非同期       | 外部製品を変える操作は **202** と Operation を返し、画面は `GET /operations/{id}` を polling する。Operation は、その借り手として操作できる利用者と貸し手に返す。再試行は同じ Operation を再開する                                                                              | Worker が非同期に反映する（[アーキテクチャ](architecture.md#処理の流れ)）。状態と再試行の決め方は [ADR](../adr/2026-11-20-operation-contract.md)                                                                                                                                                                                        |
| 冪等性       | 202 を返す操作は `Idempotency-Key` ヘッダーが必須。同じキーと同じ内容なら同じ応答、内容が違えば 422                                                                                                                                                                             | 再送で VM を二重に作らない                                                                                                                                                                                                                                                                                                              |
| 状態         | `desiredState` と `observedState`・`observedAt` を分ける                                                                                                                                                                                                                        | 「停止中」と「起動処理中」は同時に成り立つ（[フロントエンド](frontend.md#状態の表示)）                                                                                                                                                                                                                                                  |
| 一覧         | `{ "items": [...] }` で包む。ページングは未導入                                                                                                                                                                                                                                 | 後から `nextCursor` を足しても互換性を保てる                                                                                                                                                                                                                                                                                            |
| 本文の大きさ | 1 MiB まで                                                                                                                                                                                                                                                                      | 巨大な入力でメモリを使わせない                                                                                                                                                                                                                                                                                                          |

### HTTP status の使い分け

迷いやすいので、1か所で決める（`backend/internal/presentation/httpapi/problem.go` の `statusByKind`）。

| status | 使う場面                                                                                                                                            | 例の `code`                                                                                    |
| ------ | --------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| 400    | JSON が壊れている、パラメーターが読めない                                                                                                           | `request.malformed`                                                                            |
| 401    | ログインしていない、セッションが無効                                                                                                                | `auth.unauthenticated`                                                                         |
| 403    | 権限がなく拒否する。対象に関係なく決まる場合（Origin 不一致、貸し手専用の操作）と、見えている対象への権限がない場合（組織の管理者だけの操作）に使う | `request.cross_origin`、`auth.owner_required`、`organization.admin_required`                   |
| 404    | 対象がない、他の利用者の資源、操作できない借り手、API パスがない                                                                                    | `ssh_key.not_found`、`borrower.not_found`、`operation.not_found`、`route.not_found`            |
| 405    | パスはあるがメソッドに対応する操作がない                                                                                                            | `route.method_not_allowed`                                                                     |
| 409    | 今の状態では実行できない（重複、貸出が有効でない、上限超過、同時更新）                                                                              | `ssh_key.already_registered`、`request.concurrent_update`                                      |
| 422    | 値の検証に失敗した                                                                                                                                  | `ssh_key.unsupported_type`、`ssh_key.malformed`、`ssh_key.private_key`、`ssh_key.invalid_name` |
| 501    | 契約にあるが未実装                                                                                                                                  | `api.not_implemented`                                                                          |
| 500    | 想定外。内容は返さずログにだけ残す                                                                                                                  | `internal`                                                                                     |

## ログイン

開発用の `-dev-auth` はループバックのリスナーだけで起動できる。`POST /dev/login/{userID}` は直接のループバック接続だけを受け付け、転送ヘッダーがあるリクエストを拒否する。本番環境では有効にしない。

## SSH 公開鍵

- 受け付けるのは `ssh-ed25519` の1行だけ（F-13）。`authorized_keys` のオプション付きの行、複数行、秘密鍵は拒否する。
- 鍵データは `golang.org/x/crypto/ssh` で解析し、先頭の種別と鍵データの種別が一致することを確かめる。
- fingerprint は domain が鍵データから計算する。外から渡された値を信用しない。`ssh-keygen -l` と同じ表記（`SHA256:...`）。
- fingerprint はすべての利用者の間で一意（DB の一意制約）。他人が登録済みでも 409 `ssh_key.already_registered` を返す。

## 新しい操作の追加

手順は [`backend/AGENTS.md`](../../backend/AGENTS.md)。見本は SSH 公開鍵（`internal/*/identity`）。
