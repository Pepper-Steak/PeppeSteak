package identity

import "context"

// Repository は User 集約を保存する。実装は infrastructure に置く。
type Repository interface {
	// Add は新しい利用者を保存する。
	Add(ctx context.Context, user User) error
	// FindByID は利用者が存在しない場合に ErrUserNotFound を返す。
	FindByID(ctx context.Context, id UserID) (User, error)
	// Save は保存済みのバージョンが user.Version() と一致する場合に変更を保存する。
	// 一致しなければ ErrVersionConflict、他の利用者が同じ公開鍵を登録済みなら
	// ErrFingerprintTaken を返す。
	Save(ctx context.Context, user User) error
}

// OrganizationReader は組織を読む。所属の判定に使い、書き込みは管理のトランザクションで行う。
type OrganizationReader interface {
	// ListOrganizationsForUser は対象の利用者の所属を、組織ごとに読み取り専用の値で返す。
	ListOrganizationsForUser(ctx context.Context, id UserID) ([]UserMembership, error)
	// FindOrganization は組織がなければ ErrOrganizationNotFound を返す。
	FindOrganization(ctx context.Context, id OrganizationID) (Organization, error)
}
