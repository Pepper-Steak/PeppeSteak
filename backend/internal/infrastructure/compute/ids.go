package compute

import "github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/system"

// RandomIDs creates unguessable compute identifiers.
type RandomIDs struct{}

// NewTemplateID returns a new template identifier.
func (RandomIDs) NewTemplateID() string { return "template_" + system.RandomToken() }
