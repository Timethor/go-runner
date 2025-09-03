package schedule

import (
	"fmt"
	"time"
)

var _ Scheduler = (*Duration)(nil)

// Duration is a Scheduler that uses a time.Ticker to schedule
type Duration struct {
	tickRate time.Duration
	ticker   *time.Ticker
}

// NewDuration creates a new Duration Scheduler
func NewDuration(tickRate time.Duration) Scheduler {
	ds := &Duration{
		tickRate: tickRate,
	}
	if tickRate > 0 {
		ds.ticker = time.NewTicker(tickRate)
	}
	return ds
}

// C returns the channel for the ticker
func (d *Duration) C() <-chan time.Time {
	if d.ticker == nil || d.tickRate == 0 {
		return nil
	}
	return d.ticker.C
}

// Descriptor returns a string describing the schedule
func (d *Duration) Descriptor() string {
	if d.ticker == nil || d.tickRate == 0 {
		return "No active schedule"
	}
	return fmt.Sprintf("Every %s", d.tickRate.String())
}

// Stop stops the ticker
func (d *Duration) Stop() {
	if d.ticker != nil {
		d.ticker.Stop()
	}
}

// TickRate returns the tick rate of the system
func (d *Duration) TickRate() time.Duration {
	return d.tickRate
}

// SetTickRate sets the tick rate of the system to rate
func (d *Duration) SetTickRate(rate time.Duration) {
	if rate != 0 {
		d.tickRate = rate
	} else {
		d.tickRate = 0
	}
	if d.ticker != nil {
		if d.tickRate == 0 {
			d.ticker.Stop()
		} else {
			d.ticker.Reset(d.tickRate)
		}
	} else {
		d.ticker = time.NewTicker(d.tickRate)
	}
}
