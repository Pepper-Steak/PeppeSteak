// Package clock defines the shared application clock port.
package clock

import "time"

// Clock provides the current time to application use cases.
type Clock interface {
	Now() time.Time
}

// Func adapts a function to the shared Clock port.
type Func func() time.Time

// Now returns the current time from the function.
func (current Func) Now() time.Time {
	return current()
}
