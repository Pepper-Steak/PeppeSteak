package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Organization は Organization 集約ルートの行を定義する（D-79〜D-82）。
type Organization struct{ ent.Schema }

// Fields は組織の列を定義する。GitHub の Org とドメインの重複は管理のトランザクションで確かめる。
func (Organization) Fields() []ent.Field {
	return []ent.Field{
		field.String("id").Immutable().NotEmpty(),
		field.String("kind").NotEmpty(),
		field.String("name").NotEmpty(),
		field.String("purpose").Default(""),
		field.String("status").NotEmpty(),
		field.String("applicant_id").Immutable().Default(""),
		field.String("google_mode").Default(""),
		field.String("google_domain").Default(""),
		field.Bool("workspace_can_create").Default(false),
		field.String("github_org_id").Default(""),
		field.String("github_org_name").Default(""),
		field.Time("created_at").Immutable(),
		// version は楽観ロック用。SaveOrganization が WHERE 句で比較する。
		field.Int("version").Default(1),
	}
}

// Indexes は申請者と連携先での検索に使う。
func (Organization) Indexes() []ent.Index {
	return []ent.Index{index.Fields("applicant_id"), index.Fields("github_org_id")}
}

// Annotations は identity のテーブル名を付ける。
func (Organization) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "identity_organizations"}}
}

// OrganizationMembership は組織の集約が所有する、経路ごとの所属の行を定義する。
type OrganizationMembership struct{ ent.Schema }

// Fields は所属の列を定義する。admin は利用者ごとの値を各行に写す。
func (OrganizationMembership) Fields() []ent.Field {
	return []ent.Field{
		field.String("id").Immutable().NotEmpty(),
		field.String("organization_id").Immutable().NotEmpty(),
		field.String("user_id").Immutable().NotEmpty(),
		field.String("route").Immutable().NotEmpty(),
		field.Bool("admin").Default(false),
		field.Time("verified_at").Optional().Nillable(),
		field.Int("position").Immutable(),
	}
}

// Indexes は同じ経路の所属を1つに限る。
func (OrganizationMembership) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("organization_id", "user_id", "route").Unique(),
		index.Fields("user_id"),
	}
}

// Annotations は identity のテーブル名を付ける。
func (OrganizationMembership) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "identity_organization_memberships"}}
}

// OrganizationExclusion は組織の管理者が外した Workspace の経路の利用者を記録する（D-78）。
type OrganizationExclusion struct{ ent.Schema }

// Fields は除外の列を定義する。
func (OrganizationExclusion) Fields() []ent.Field {
	return []ent.Field{
		field.String("id").Immutable().NotEmpty(),
		field.String("organization_id").Immutable().NotEmpty(),
		field.String("user_id").Immutable().NotEmpty(),
	}
}

// Indexes は同じ利用者の除外を1つに限る。
func (OrganizationExclusion) Indexes() []ent.Index {
	return []ent.Index{index.Fields("organization_id", "user_id").Unique()}
}

// Annotations は identity のテーブル名を付ける。
func (OrganizationExclusion) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "identity_organization_exclusions"}}
}
