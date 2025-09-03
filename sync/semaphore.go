package sync

import (
	"context"
)

type Semaphore struct {
	locks chan struct{}
}

// NewSemaphore initializes a new Semaphore to the maxConcurrency provided
func NewSemaphore(maxConcurrency int) *Semaphore {
	return &Semaphore{
		locks: make(chan struct{}, maxConcurrency),
	}
}

// Acquire is a potentially blocking request to access the resource
func (s *Semaphore) Acquire() {
	s.locks <- struct{}{}
}

// AcquireWithContext is a potentially blocking request to access the resource
// will unblock when either the resource becomes available or the context expires,
// whichever comes first
func (s *Semaphore) AcquireWithContext(ctx context.Context) bool {
	select {
	case <-ctx.Done():
		return false
	case s.locks <- struct{}{}:
		return true
	}
}

// Release releases a slot back into the available pool
func (s *Semaphore) Release() {
	<-s.locks
}

// HasAvailability checks if the pool has at least one slot available
func (s *Semaphore) HasAvailability() bool {
	return cap(s.locks) > len(s.locks)
}
