package tempo

import (
	"context"
	"time"
)

// DoIfNotDoneBy executes the provided function at regular intervals until the context is cancelled.
func DoIfNotDoneBy(do func(), after time.Duration) context.CancelFunc {
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		a := time.After(after)
		for {
			select {
			case <-ctx.Done():
				return
			case <-a:
				do()
			}
		}
	}()
	return cancel
}
