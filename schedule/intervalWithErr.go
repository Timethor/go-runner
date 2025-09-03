package schedule

import (
	"context"
	"fmt"
	"github.com/Timethor/go-runner/sync"
	"time"
)

var _ Scheduler = (*NearestIntervalWithErr)(nil)

// NearestIntervalWithErr is a scheduler that emits ticks at the nearest interval
type NearestIntervalWithErr struct {
	ch          chan time.Time
	interval    time.Duration
	errInterval time.Duration
	offset      time.Duration
	isError     bool
	stopCh      chan struct{}
	runLocker   *sync.Semaphore
}

// NewNearestIntervalWithErr creates a new NearestIntervalWithErr scheduler
func NewNearestIntervalWithErr(interval, errInterval time.Duration) Scheduler {
	ds := &NearestIntervalWithErr{
		ch:          make(chan time.Time),
		stopCh:      make(chan struct{}),
		interval:    interval,
		errInterval: errInterval,
		runLocker:   sync.NewSemaphore(1),
	}
	go ds.doSuccessTicker()
	ds.waitForTicking()
	return ds
}

// NewNearestIntervalWithErrWithOffset creates a new NearestIntervalWithErr scheduler with an offset
func NewNearestIntervalWithErrWithOffset(interval, errInterval, offset time.Duration) Scheduler {
	ds := &NearestIntervalWithErr{
		ch:          make(chan time.Time),
		stopCh:      make(chan struct{}),
		interval:    interval,
		errInterval: errInterval,
		offset:      offset,
		runLocker:   sync.NewSemaphore(1),
	}
	go ds.doSuccessTicker()
	ds.waitForTicking()
	return ds
}

func (d *NearestIntervalWithErr) waitForTicking() {
	t := 1 * time.Millisecond
	for { // Allow ticker to start and acquire the semaphore before returning
		time.Sleep(t)
		if !d.runLocker.HasAvailability() {
			break
		}
		t *= 2 // Exponentially back off to avoid busy waiting
		if t > 50*time.Millisecond {
			break
		}
	}
}

// C returns the channel that emits ticks
func (d *NearestIntervalWithErr) C() <-chan time.Time {
	if d.ch == nil ||
		(d.isError && d.errInterval == 0) ||
		(!d.isError && d.interval == 0) {
		return nil
	}
	return d.ch
}

// Descriptor returns a string describing the schedule
func (d *NearestIntervalWithErr) Descriptor() string {
	if d.ch == nil ||
		(d.isError && d.errInterval == 0) ||
		(!d.isError && d.interval == 0) {
		return "No active schedule"
	}
	extra := ""
	if d.offset > 0 {
		extra = fmt.Sprintf(" plus %s", d.offset.String())
	}
	return fmt.Sprintf("Every nearest %s%s, or once %s after error", d.interval.String(), extra, d.errInterval.String())
}

// Stop stops the scheduler
func (d *NearestIntervalWithErr) Stop() {
	if !d.runLocker.HasAvailability() {
		d.stopCh <- struct{}{}
	}
}

// Error returns true if the scheduler is in error state
func (d *NearestIntervalWithErr) Error() bool {
	return d.isError
}

// SetError sets the error state of the scheduler
func (d *NearestIntervalWithErr) SetError(isError bool) {
	if isError {
		d.isError = true
		d.Stop()
		go d.doErrorTicker()
		return
	}

	if d.isError {
		d.isError = false
		d.Stop()
		go d.doSuccessTicker()
	}
}

func (d *NearestIntervalWithErr) initialOffset() time.Duration {
	if d.offset == 0 {
		return d.interval
	}
	return d.offset
}

func (d *NearestIntervalWithErr) doSuccessTicker() {
	if d.interval == 0 {
		return
	}
	x, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancel()
	if d.runLocker.AcquireWithContext(x) {
		defer d.runLocker.Release()
		for {
			t := time.Now()
			nextRun := t.Add(d.initialOffset()).Truncate(d.interval).Add(d.offset)
			select {
			case <-d.stopCh:
				return
			case <-time.After(nextRun.Sub(t)):
				d.ch <- nextRun
			}
		}
	}
}

func (d *NearestIntervalWithErr) doErrorTicker() {
	if d.errInterval == 0 {
		return
	}
	x, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancel()
	if d.runLocker.AcquireWithContext(x) {
		defer d.runLocker.Release()
		select {
		case <-d.stopCh:
			return
		case <-time.After(d.errInterval):
			d.ch <- time.Now()
		}
	}
}
