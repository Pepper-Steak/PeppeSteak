package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Invitation stores only a digest of the single-use invitation token.
type Invitation struct{ ent.Schema }

// Fields defines invitation persistence.
func (Invitation) Fields() []ent.Field {
	return []ent.Field{
		field.String("id").Immutable().NotEmpty(),
		field.String("user_id").Immutable().NotEmpty(),
		field.String("organization_id").Immutable().Default(""),
		field.String("digest").Immutable().NotEmpty(),
		field.Time("expires_at").Immutable(),
		field.Bool("consumed").Default(false),
	}
}

// Edges links each invitation to its recipient.
func (Invitation) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).
			Ref("invitations").
			Field("user_id").
			Unique().
			Required().
			Immutable(),
	}
}

// Indexes prevents two invitations from using the same token digest.
func (Invitation) Indexes() []ent.Index {
	return []ent.Index{index.Fields("digest").Unique(), index.Fields("user_id")}
}

// Annotations names the identity table.
func (Invitation) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "identity_invitations"}}
}

// ExternalIdentity stores an identity provider's verified subject.
type ExternalIdentity struct{ ent.Schema }

// Edges links each external identity to its owner.
func (ExternalIdentity) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).
			Ref("external_identities").
			Field("user_id").
			Unique().
			Required().
			Immutable(),
	}
}

// Fields defines an external identity link.
func (ExternalIdentity) Fields() []ent.Field {
	return []ent.Field{
		field.String("id").Immutable().NotEmpty(),
		field.String("user_id").Immutable().NotEmpty(),
		field.String("issuer").Immutable().NotEmpty(),
		field.String("subject").Immutable().NotEmpty(),
		field.String("display_name"),
		field.Time("linked_at").Immutable(),
	}
}

// Indexes enforces global ownership of provider identities.
func (ExternalIdentity) Indexes() []ent.Index {
	return []ent.Index{index.Fields("issuer", "subject").Unique(), index.Fields("user_id")}
}

// Annotations names the identity table.
func (ExternalIdentity) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "identity_external_identities"}}
}
