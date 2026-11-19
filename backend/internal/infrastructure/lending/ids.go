package lending

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"

	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/lending"
)

const randomIDBytes = 16

// RandomIDs creates unguessable lending and operation identifiers.
type RandomIDs struct{}

// NewLendingID returns a new lending identifier.
func (RandomIDs) NewLendingID() domain.ID { return domain.ID("lending_" + randomHex()) }

// NewOperationID returns a new operation identifier.
func (RandomIDs) NewOperationID() app.OperationID {
	return app.OperationID("operation_" + randomHex())
}

func randomHex() string {
	value := make([]byte, randomIDBytes)

	_, err := rand.Read(value)
	if err != nil {
		panic(fmt.Sprintf("read random bytes: %v", err))
	}

	return hex.EncodeToString(value)
}
