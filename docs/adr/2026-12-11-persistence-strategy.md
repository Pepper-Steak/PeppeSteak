---
status: adopted
---

# 管理 DB の保存方式をコンテキスト間で統一する

## 背景

管理 DB は SQLite で、コンテキストごとにマイグレーションを記録している。現在の保存 adapter は identity が Ent、lending と compute が `database/sql` の手書き SQL であり、スキーマ定義・クエリ記述・生成方法が分かれている。

identity の Ent 生成コードは `backend/internal/infrastructure/identity/ent/` に約 19,700 行ある。既存の SQL マイグレーションは起動時に埋め込みファイルから前進適用し、適用済みファイルは書き換えない。`TestMigrationsMatchEntSchema` は identity の SQL マイグレーションを適用した後、Ent が必要とする追加 DDL がないことを確認している。

保存方式の統一は、application の port、集約境界、HTTP 契約、DB の製品を変える決定ではない。対象は現在保存 adapter がある identity・lending・compute とする。Issue #10 で扱う processmanager の保存 adapter は、共有 Operation 保存先が決まるまで対象に含めない。

## 決定

identity・lending・compute の保存 adapter は sqlc に統一する。管理 DB は SQLite のままとし、現行の migration runner と運用を維持する。

- ドライバは pure Go の `modernc.org/sqlite` とし、CGO なしでビルドする。
- 各コンテキストのマイグレーションは番号付き SQL ファイルを正本として版管理し、バイナリに埋め込んで受け付け開始前に適用する。未知の scope・版や失敗記録がある場合は起動を止める。
- 未適用のマイグレーションがあり、その適用前の複製がまだない場合に `VACUUM INTO` で複製する。既存の複製は上書きしない。適用は前進のみとし、ファイルごとに transaction で行う。切り戻しは更新直後に前の版のバイナリと適用前の複製を組み合わせる場合に限り、それ以降は修正版で前進する。
- 借り手ごとの認可、予約の競合、再試行の冪等性は application で検証する。Repository は実 SQLite を使い、対象分離・DB 制約・版番号の競合検出を確認する。一時ファイルの DB で同時予約、再起動後の復元、既存データを保ったマイグレーションも検証する。
- sqlc の生成型は各コンテキストの infrastructure に閉じ、application と domain には持ち込まない。コンテキストごとに独立した query package を生成し、集約をまたぐ JOIN は作らない。

D-34 の SQLite 採用と集約境界、D-35 の application・実 SQLite による振る舞いの検証、D-53 のドライバ・起動前適用・バックアップ・前進のみの運用は維持する。置き換えるのは保存 adapter、Ent の型検査、Ent schema からの migration 生成方法である。

比較した案は次のとおり。

| 案 | 移行量 | クエリと型 | マイグレーション | テストと主なリスク |
| --- | --- | --- | --- | --- |
| (a) 全コンテキストを Ent | lending・compute の SQL adapter と schema を Ent に移し、既存 identity の Ent を保つ。Ent の生成コードはさらに増える | Ent のスキーマと生成 API に統一する。各コンテキストの Ent 型は infrastructure に閉じ、集約をまたぐ edge は作らない | D-53 の「Ent schema から SQL を生成し、既存 runner で前進適用」を保つ。適用済み migration は残し、差分は新しい migration にする | `TestMigrationsMatchEntSchema` を各コンテキストの Ent schema と migration の照合に拡張する。Ent の型検査と既存 SQLite の統合検証を保てる一方、生成物と Ent 固有の API が増える |
| (b) 全コンテキストを sqlc | identity の Ent adapter・schema を SQL query と row mapping に移し、lending・compute は既存 SQL を sqlc の query と生成コードに置き換える。現行 Ent 生成コード約 19,700 行を削除できる | SQL を明示して記述し、sqlc の生成メソッドと行型で query ごとの入出力を表す。nullable な `verified_at` は `database/sql.NullTime` に対応付ける。コンテキストごとに別の query package を生成する | 既存の forward-only SQL migration と `database.MigrateAll` を維持する。identity の既存 migration にはデータ補正もあるため、runner で再生した最終 DDL snapshot を sqlc schema 入力に使う。既存 migration の名前と内容は保ち、以降は新規 migration を追加する | `TestMigrationsMatchEntSchema` を削除し、migration runner からの schema snapshot 生成と sqlc 出力の差分チェック、各コンテキストの SQLite migration 適用、repository の統合テストで検証する。query は実際の migration 結果に対して生成時に検査する |
| (c) 全コンテキストを手書き `database/sql` | identity の Ent adapter・schema を手書きの SQL query、scan、row mapping に移す。lending・compute の既存方式は保つ。現行 Ent 生成コード約 19,700 行を削除できる | DB 操作をすべて明示できるが、クエリと Go の引数・結果の対応を生成時に検査しない | 既存の SQL migration と `database.MigrateAll` を維持する。適用済み migration は変更しない | `TestMigrationsMatchEntSchema` は削除し、SQLite migration と全 repository 操作を実 DB で検証するテストに置き換える。型不一致や列名違いの検出が統合テストに寄り、クエリと Go の対応を手で維持する必要がある |

## 理由

sqlc を採用する。lending・compute ですでに使っている SQL と一つの書き方に揃えながら、手書き SQL 案より query の引数と結果を生成コードで型付けできる。Ent の生成物を削減でき、現在の migration ファイルと起動時の適用手順も維持できる。sqlc は query と schema の SQL からコードを生成し、migration の適用そのものは行わないため、現在の `database.MigrateAll` と役割を分ける。

既存 migration はファイル名も内容も変更しない。sqlc の SQLite schema parser は identity の既存データ補正を含む migration を直接の schema 入力にできないため、`cmd/generate-sqlc-schema` が実際の migration runner で各コンテキストの SQL を一時 DB に適用し、最終 DDL を sqlc の schema 入力へ出力する。生成差分チェックと実 SQLite の repository テストを CI で再現する。migration が変わったときはこの snapshot も同じ処理で更新し、手編集しない。

sqlc は schema と query のパスにファイル一覧を指定でき、SQL からコードを生成するが migration の適用は行わない。Ent は自動 migration と versioned migration の両方を持ち、versioned migration では既存 migration を再生して schema の差分を作れる。詳細は [sqlc configuration](https://docs.sqlc.dev/en/latest/reference/config.html)、[sqlc schema migrations](https://docs.sqlc.dev/en/latest/howto/ddl.html)、[Ent versioned migrations](https://entgo.io/docs/versioned-migrations/) を参照。

どの案でも、application の認可・不変条件、短い transaction、外部 API の transaction 外実行、DB のデータと既存 migration を保つ検証は維持する。物理スキーマの変更が不要ならデータ移行は行わない。必要になった場合は新しい versioned migration に変換・バックフィルを記述し、既存の migration は編集しない。

## 既存 ADR との関係

- [D-34](d-34.md) の Ent 採用、[D-35](d-35.md) の Ent 型検査、[D-53](d-53.md) の Ent schema による migration 生成を本 ADR で置き換える。埋め込み、起動前の適用、バックアップ、前進のみ、ファイル単位の transaction は維持する。
- D-36 の SQLite transaction の短さ、競合の再試行、外部 API の分離、将来の PostgreSQL 再評価は、どの案でも維持する。

## 状態

採用。実装は sqlc v1.31.1 を使い、現行の migration runner と SQLite を維持する。
