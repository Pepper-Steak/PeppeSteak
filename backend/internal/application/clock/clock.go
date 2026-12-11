// Package clock defines the shared application clock port.
package clock

import "time"

// Clock provides the current time to application use cases.
type Clock interface {
	Now() time.Time
}
