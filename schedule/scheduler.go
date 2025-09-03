package schedule

import (
	"time"
)

// Scheduler is an interface that defines a generic scheduling mechanism meant for use in a System
type Scheduler interface {
	C() <-chan time.Time
	Descriptor() string
	Stop()
}
