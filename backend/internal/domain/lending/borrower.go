package lending

// UserID は個人の借り手を識別する。
type UserID string

// OrganizationID は組織の借り手を識別する。
type OrganizationID string

// Borrower は個人か組織のどちらか一方を参照する値である。
type Borrower struct {
	id   string
	kind borrowerKind
}

type borrowerKind uint8

const (
	individual borrowerKind = iota + 1
	organization
)

// NewBorrower は個人と組織の ID が一方だけ指定されたことを検査する。
func NewBorrower(userID UserID, organizationID OrganizationID) (Borrower, error) {
	switch {
	case userID != "" && organizationID == "":
		return Borrower{id: string(userID), kind: individual}, nil
	case userID == "" && organizationID != "":
		return Borrower{id: string(organizationID), kind: organization}, nil
	default:
		return Borrower{}, ErrInvalidBorrower
	}
}

// UserID は個人の ID を返す。組織の借り手では空になる。
func (b Borrower) UserID() UserID {
	if b.kind == individual {
		return UserID(b.id)
	}

	return ""
}

// OrganizationID は組織の ID を返す。個人の借り手では空になる。
func (b Borrower) OrganizationID() OrganizationID {
	if b.kind == organization {
		return OrganizationID(b.id)
	}

	return ""
}

// ID は API で使う借り手の ID を返す。
func (b Borrower) ID() string {
	return b.id
}
