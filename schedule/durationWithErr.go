package schedule

import (
	"fmt"
	"time"
)

var _ Scheduler = (*DurationWithErr)(nil)

// DurationWithErr is a Scheduler that uses a time.Ticker to schedule, supports an error state
type DurationWithErr struct {
	interval    time.Duration
	errInterval time.Duration
	ticker      *time.Ticker
	isError     bool
}

// NewDurationWithErr creates a new DurationWithErr Scheduler
func NewDurationWithErr(interval, errInterval time.Duration) Scheduler {
	ds := &DurationWithErr{
		interval:    interval,
		errInterval: errInterval,
	}
	if interval > 0 {
		ds.ticker = time.NewTicker(interval)
	}
	return ds
}

// C returns the channel for the ticker
func (d *DurationWithErr) C() <-chan time.Time {
	if d.ticker == nil ||
		(d.isError && d.errInterval == 0) ||
		(!d.isError && d.interval == 0) {
		return nil
	}
	return d.ticker.C
}

// Descriptor returns a string describing the schedule
func (d *DurationWithErr) Descriptor() string {
	if d.ticker == nil ||
		(d.isError && d.errInterval == 0) ||
		(!d.isError && d.interval == 0) {
		return "No active schedule"
	}
	return fmt.Sprintf("Every %s, or every %s while in error state", d.interval.String(), d.errInterval.String())
}

// Stop stops the ticker
func (d *DurationWithErr) Stop() {
	if d.ticker != nil {
		d.ticker.Stop()
	}
}

// TickRate returns the tick rate of the system
func (d *DurationWithErr) TickRate() time.Duration {
	return d.interval
}

// SetTickRate sets the tick rate of the system to rate
func (d *DurationWithErr) SetTickRate(rate time.Duration) {
	if rate != 0 {
		d.interval = rate
	} else {
		d.interval = 0
	}
	if d.ticker != nil {
		if d.interval == 0 {
			d.ticker.Stop()
		} else {
			d.ticker.Reset(d.interval)
		}
	} else if d.interval != 0 {
		d.ticker = time.NewTicker(d.interval)
	}
}

func (d *DurationWithErr) updateTicker(interval time.Duration) {
	if d.ticker != nil {
		if interval == 0 {
			d.ticker.Stop()
		} else {
			d.ticker.Reset(interval)
		}
	} else if interval != 0 {
		d.ticker = time.NewTicker(interval)
	}
}

// SetError sets the error state of the scheduler
func (d *DurationWithErr) SetError(isError bool) {
	if isError {
		d.updateTicker(d.errInterval)
		d.isError = true
		return
	}

	if d.isError {
		d.isError = false
		d.updateTicker(d.interval)
	}
}
