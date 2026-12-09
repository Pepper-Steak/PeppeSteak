// Package schema は identity の Ent テーブルを定義する。変更後は
// `make -C backend generate` を実行する。集約間は Ent の edge ではなく ID で結ぶ（D-34）。
package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// User は User 集約ルートの行を定義する。
type User struct {
	ent.Schema
}

// Fields は User テーブルの列を定義する。
func (User) Fields() []ent.Field {
	return []ent.Field{
		field.String("id").Immutable().NotEmpty(),
		field.String("display_name").NotEmpty(),
		field.String("role").NotEmpty(),
		field.Bool("personal_invite").Default(false).Immutable(),
		// version は楽観ロック用。Save が WHERE 句で比較する。
		field.Int("version").Default(1),
	}
}

// Edges は同じ User 集約に属する公開鍵の所有関係を定義する。
func (User) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("ssh_keys", SSHKey.Type),
		edge.To("external_identities", ExternalIdentity.Type),
	}
}

// Annotations は User テーブルの注釈を定義する。
func (User) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "identity_users"}}
}

// SSHKey は User 集約が所有する行を定義する。
type SSHKey struct {
	ent.Schema
}

// Fields は SSHKey テーブルの列を定義する。
func (SSHKey) Fields() []ent.Field {
	return []ent.Field{
		field.String("id").Immutable().NotEmpty(),
		field.String("user_id").Immutable().NotEmpty(),
		field.String("name").NotEmpty(),
		field.String("algorithm").NotEmpty(),
		field.Bytes("key_data").NotEmpty(),
		field.String("fingerprint").NotEmpty(),
		field.Time("created_at").Immutable(),
	}
}

// Edges は公開鍵の所有者を必須とし、SQLite に外部キーを生成する。
func (SSHKey) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).
			Ref("ssh_keys").
			Field("user_id").
			Unique().
			Required().
			Immutable(),
	}
}

// Indexes は SSHKey テーブルのインデックスを定義する。
func (SSHKey) Indexes() []ent.Index {
	return []ent.Index{
		// 踏み台が fingerprint で借り手を識別するため、全利用者の間で一意にする。
		index.Fields("fingerprint").Unique(),
		index.Fields("user_id"),
	}
}

// Annotations は SSHKey テーブルの注釈を定義する。
func (SSHKey) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "identity_ssh_keys"}}
}

// AuditRecord is an append-only record of a security relevant decision.
type AuditRecord struct {
	ent.Schema
}

// Fields defines the data kept for an audit event. Credentials and request bodies are excluded.
func (AuditRecord) Fields() []ent.Field {
	return []ent.Field{
		field.Time("occurred_at").Immutable().Default(time.Now),
		field.String("request_id").Immutable().NotEmpty(),
		field.String("actor_id").Immutable().Default(""),
		field.String("source_ip").Immutable().Default(""),
		field.String("method").Immutable().Default(""),
		field.String("action").Immutable().NotEmpty(),
		field.String("target").Immutable().Default(""),
		field.String("result").Immutable().NotEmpty(),
		field.String("reason").Immutable().NotEmpty(),
	}
}

// Annotations names the audit table within the identity context.
func (AuditRecord) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "identity_audit_records"}}
}
