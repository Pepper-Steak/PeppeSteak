---
status: proposed
---

# 管理 DB の保存方式をコンテキスト間で統一する

## 背景

管理 DB は SQLite で、コンテキストごとにマイグレーションを記録している。現在の保存 adapter は identity が Ent、lending と compute が `database/sql` の手書き SQL であり、スキーマ定義・クエリ記述・生成方法が分かれている。

identity の Ent 生成コードは `backend/internal/infrastructure/identity/ent/` に約 19,700 行ある。既存の SQL マイグレーションは起動時に埋め込みファイルから前進適用し、適用済みファイルは書き換えない。`TestMigrationsMatchEntSchema` は identity の SQL マイグレーションを適用した後、Ent が必要とする追加 DDL がないことを確認している。

保存方式の統一は、application の port、集約境界、HTTP 契約、DB の製品を変える決定ではない。対象は現在保存 adapter がある identity・lending・compute とする。Issue #10 で扱う processmanager の保存 adapter は、共有 Operation 保存先が決まるまで対象に含めない。

## 決定

次のいずれかに統一することを提案する。採用方式は未決であり、この ADR の作成では実装を始めない。

| 案 | 移行量 | クエリと型 | マイグレーション | テストと主なリスク |
| --- | --- | --- | --- | --- |
| (a) 全コンテキストを Ent | lending・compute の SQL adapter と schema を Ent に移し、既存 identity の Ent を保つ。Ent の生成コードはさらに増える | Ent のスキーマと生成 API に統一する。各コンテキストの Ent 型は infrastructure に閉じ、集約をまたぐ edge は作らない | D-53 の「Ent schema から SQL を生成し、既存 runner で前進適用」を保つ。適用済み migration は残し、差分は新しい migration にする | `TestMigrationsMatchEntSchema` を各コンテキストの Ent schema と migration の照合に拡張する。Ent の型検査と既存 SQLite の統合検証を保てる一方、生成物と Ent 固有の API が増える |
| (b) 全コンテキストを sqlc | identity の Ent adapter・schema を SQL query と row mapping に移し、lending・compute は既存 SQL を sqlc の query と生成コードに置き換える。現行 Ent 生成コード約 19,700 行を削除できる | SQL を明示して記述し、sqlc の生成型・メソッドで引数と結果を型付けする。コンテキストごとに別の query package を生成する | 既存の forward-only SQL migration と `database.MigrateAll` を維持する。現行の単一 `.sql` ファイル名を変えず、sqlc の schema 入力には既存 migration を順序付きのファイル一覧で指定する。以降は新規 migration を追加する | `TestMigrationsMatchEntSchema` は削除し、sqlc の生成差分チェック、各コンテキストの SQLite migration 適用、repository の統合テストで置き換える。クエリを schema 入力に対して生成時に検査できる。sqlc が現行 SQLite DDL を扱えることを実装開始前の技術確認条件とする |
| (c) 全コンテキストを手書き `database/sql` | identity の Ent adapter・schema を手書きの SQL query、scan、row mapping に移す。lending・compute の既存方式は保つ。現行 Ent 生成コード約 19,700 行を削除できる | DB 操作をすべて明示できるが、クエリと Go の引数・結果の対応を生成時に検査しない | 既存の SQL migration と `database.MigrateAll` を維持する。適用済み migration は変更しない | `TestMigrationsMatchEntSchema` は削除し、SQLite migration と全 repository 操作を実 DB で検証するテストに置き換える。型不一致や列名違いの検出が統合テストに寄り、クエリと Go の対応を手で維持する必要がある |

## 推奨

(b) の sqlc に統一することを推奨する。lending・compute ですでに使っている SQL と一つの書き方に揃えながら、手書き SQL 案より query の引数と結果を生成コードで型付けできる。Ent の生成物を削減でき、現在の migration ファイルと起動時の適用手順も維持できる。sqlc は query と schema の SQL からコードを生成し、migration の適用そのものは行わないため、現在の `database.MigrateAll` と役割を分けられる。

既存 migration はファイル名も内容も変更しない。sqlc の schema 入力に現行ファイルを順序付きで指定できること、生成・lint・実 SQLite の repository テストを CI で再現できることを実装開始時に確認する。SQLite DDL の生成解析に問題があり、既存 migration の改名や編集を必要とする場合は実装を止め、別の方式を含めて再提案する。

sqlc は schema と query のパスにファイル一覧を指定でき、SQL からコードを生成するが migration の適用は行わない。Ent は自動 migration と versioned migration の両方を持ち、versioned migration では既存 migration を再生して schema の差分を作れる。詳細は [sqlc configuration](https://docs.sqlc.dev/en/latest/reference/config.html)、[sqlc schema migrations](https://docs.sqlc.dev/en/latest/howto/ddl.html)、[Ent versioned migrations](https://entgo.io/docs/versioned-migrations/) を参照。

どの案でも、application の認可・不変条件、短い transaction、外部 API の transaction 外実行、DB のデータと既存 migration を保つ検証は維持する。物理スキーマの変更が不要ならデータ移行は行わない。必要になった場合は新しい versioned migration に変換・バックフィルを記述し、既存の migration は編集しない。

## 既存 ADR との関係

- D-34 は Ent を採用しており、(b) または (c) を決定する場合は置き換える。承認されるまでは D-34 が有効である。
- D-35 の Ent 型検査の記述は、(b) なら sqlc の生成コード検査、(c) なら実 SQLite の repository テストへ置き換える。認可・競合・再起動後の復元・既存データ保持の検証は維持する。
- D-53 の migration 生成元は、(b) または (c) を決定する場合に SQL migration を正本とする記述へ置き換える。埋め込み、起動前の適用、バックアップ、前進のみ、ファイル単位の transaction という運用規則は維持する。(a) では D-53 を維持する。
- D-36 の SQLite transaction の短さ、競合の再試行、外部 API の分離、将来の PostgreSQL 再評価は、どの案でも維持する。

## 状態

提案。採用方式の決定待ち。承認までは保存 adapter の統一に着手しない。
