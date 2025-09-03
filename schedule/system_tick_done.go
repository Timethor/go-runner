package schedule

import (
	"fmt"
	"time"
)

var _ Scheduler = (*SystemTickComplete)(nil)

type SystemTickComplete struct {
	doneCh     <-chan time.Time
	systemName string
}

func NewSystemTickDone(name string, doneCh <-chan time.Time) Scheduler {
	ds := &SystemTickComplete{
		doneCh:     doneCh,
		systemName: name,
	}
	return ds
}

func (d *SystemTickComplete) C() <-chan time.Time {
	return d.doneCh
}

func (d *SystemTickComplete) Descriptor() string {
	if d.doneCh == nil {
		return "No active schedule"
	}
	return fmt.Sprintf("Every completed tick of system %s", d.systemName)
}

func (d *SystemTickComplete) Stop() {
	if d.doneCh != nil {
		d.doneCh = nil
	}
}
