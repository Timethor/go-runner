package go_runner

import (
	"context"
	"github.com/Timethor/go-runner/schedule"
	"time"
)

// System describes the bare minimum of what is considered a system
type System interface {
	systemInfo
	systemControls
	Update(ctx context.Context)
}

// SystemTickReason describes the reason for a System's tick
type SystemTickReason uint8

const (
	// Periodic describes a tick that was initiated by the System's ticker
	Periodic SystemTickReason = iota
	// ForceRun describes a tick that was initiated by a force run command
	ForceRun
	// ForceRunReset describes a tick that was initiated by a force run command with the ticker reset option set
	ForceRunReset
	// Immediate describes a tick that was initiated because the RunImmediately option was set
	Immediate
)

// SystemTickResult describes the result of a System's tick
type SystemTickResult uint8

const (
	// ResultUnknown describes a tick that did not have a result specified
	ResultUnknown SystemTickResult = iota
	// ResultPending describes a tick that has yet to complete
	ResultPending
	// ResultSuccess describes a tick that ran without error
	ResultSuccess
	// ResultPartialSuccess describes a tick that ran with some success
	ResultPartialSuccess
	// ResultFail describes a tick that ran with an error
	ResultFail
	// ResultTerminated describes a tick that was running successfully but was forcefully terminated by a user
	ResultTerminated
)

// SystemTickMeta contains meta data about a given system tick
type SystemTickMeta struct {
	UUID     string           `json:"uuid"`
	Start    time.Time        `json:"start"`
	Stop     *time.Time       `json:"stop"`
	Duration time.Duration    `json:"duration"`
	Type     SystemTickReason `json:"type"`
	Result   SystemTickResult `json:"result"`
}

// SystemStats holds all stats available for a system
type SystemStats struct {
	SystemName        string          `json:"system_name"`
	MovingAvg5        time.Duration   `json:"moving_avg_5"`
	MovingAvg20       time.Duration   `json:"moving_avg_20"`
	MovingAvg50       time.Duration   `json:"moving_avg_50"`
	TickRate          time.Duration   `json:"tick_rate"`
	LastCompletedTick *SystemTickMeta `json:"last_completed_tick,omitempty"`
	InProgressTick    *SystemTickMeta `json:"in_progress_tick,omitempty"`
	TickCount         uint            `json:"tick_count"`
	Uptime            time.Duration   `json:"uptime"`
	Active            bool            `json:"active"`
	IsTicking         bool            `json:"is_ticking"`
	IsRunning         bool            `json:"is_running"`
}

// CONTROLS

type systemScheduleControl interface {
	SetSchedule(sch schedule.Scheduler)
}

type systemStatusControl interface {
	Activate()
	Deactivate()
}

type systemLifecycleControl interface {
	StopCurrentTick()
	Tick(trigger SystemTickReason)
	TryTick(trigger SystemTickReason) bool
	TryTickWithReset(trigger SystemTickReason) bool
	SetPreTickCallbacks([]func(ctx context.Context))
	SetPostTickCallbacks([]func(ctx context.Context))
	AddPreTickCallback(func(ctx context.Context))
	AddPostTickCallback(func(ctx context.Context))
	SetTeardownCallback(func())
	SetTickResult(result SystemTickResult)
	RunCompleteC() <-chan time.Time
}

type systemControls interface {
	systemScheduleControl
	systemStatusControl
	systemLifecycleControl
}

// INFO

type systemScheduleInfo interface {
	Schedule() schedule.Scheduler
}

type systemStatusInfo interface {
	Active() bool
	TryActive() (bool, error)
}

type systemLifecycleInfo interface {
	Uptime() time.Duration
	TickCount() uint
}

type systemInfo interface {
	systemScheduleInfo
	systemStatusInfo
	systemLifecycleInfo
	Name() string
	Stats() SystemStats
}

// Initializer provides initialization functionality
type Initializer interface {
	Init()
}

type baseSystem interface {
	Init(func(ctx context.Context))
}

// hasBaseSystem describes a System that is composed of another type of System.
// The Base method returns the System's base system.
// That System's base system can also have its own base system, and so on, creating a composition tree or chain.
type hasBaseSystem interface {
	base() baseSystem
}
