package lending

import (
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/lending"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/system"
)

// RandomIDs creates unguessable lending and operation identifiers.
type RandomIDs struct{}

// NewLendingID returns a new lending identifier.
func (RandomIDs) NewLendingID() domain.ID { return domain.ID("lending_" + randomHex()) }

// NewOperationID returns a new operation identifier.
func (RandomIDs) NewOperationID() app.OperationID {
	return app.OperationID("operation_" + randomHex())
}

func randomHex() string { return system.RandomToken() }
