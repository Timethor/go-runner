package go_runner

import (
	"context"
	"github.com/Timethor/go-runner/schedule"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestBaseSystemNew(t *testing.T) {
	n := NewBaseSystem()
	assert.False(t, n.RunImmediately)
	assert.False(t, n.Active())
	assert.Equal(t, 0.0, n.TickRate().Seconds())
	assert.Equal(t, uint(0), n.TickCount())
	assert.Equal(t, uint(0), n.TickCount())

	n.Tick(ForceRun)

	assert.Equal(t, uint(1), n.TickCount())
	assert.Equal(t, "BaseSystem", n.Name())
	assert.Nil(t, n.inProgressTick)
	assert.NotNil(t, n.lastCompletedTick)
	assert.Greater(t, n.Uptime().Seconds(), 0.0)
	assert.True(t, n.runnerLock.HasAvailability())

	n.Init(func(_ context.Context) { time.Sleep(10 * time.Millisecond) })
	assert.Equal(t, 0.0, n.TickRate().Seconds())
	n.Activate()
	time.Sleep(100 * time.Millisecond)
	n.Deactivate()
	n.SetTickRate(10 * time.Millisecond)
	for n.Stats().IsTicking {
		time.Sleep(50 * time.Millisecond)
	}
	assert.GreaterOrEqual(t, n.TickCount(), uint(10))
}

func TestBaseSystem_Runs(t *testing.T) {
	n := NewBaseSystem()
	n.SetTickRate(100 * time.Millisecond)
	ticks := 0
	n.Init(func(_ context.Context) {
		ticks++
		time.Sleep(10 * time.Millisecond)
	})
	assert.Equal(t, 100*time.Millisecond, n.TickRate())
	now := time.Now()
	n.Activate()
	time.Sleep(550 * time.Millisecond)
	n.Deactivate()
	for n.Stats().IsTicking {
		time.Sleep(50 * time.Millisecond)
	}

	assert.Equal(t, uint(5), n.TickCount())
	assert.True(t, n.lastCompletedTick.Start.After(now))
	assert.True(t, n.lastCompletedTick.Stop.After(now))
	assert.True(t, n.lastCompletedTick.Stop.After(n.lastCompletedTick.Start))
	assert.InDelta(t, 10*time.Millisecond.Seconds(), n.lastCompletedTick.Stop.Sub(n.lastCompletedTick.Start).Seconds(), 0.05)
	assert.InDelta(t, 50*time.Millisecond.Seconds(), n.Uptime().Seconds(), 0.1)
}

func TestBaseSystem_RunsImmediately(t *testing.T) {
	n := NewBaseSystem()
	n.SetTickRate(10 * time.Second)
	ticks := 0
	n.Init(func(_ context.Context) {
		ticks++
	})
	n.RunImmediately = true
	n.Activate()
	time.Sleep(50 * time.Millisecond)
	n.Deactivate()
	time.Sleep(50 * time.Millisecond)
	n.SetTickRate(10 * time.Millisecond)
	for n.Stats().IsTicking {
		time.Sleep(50 * time.Millisecond)
	}

	assert.Equal(t, uint(1), n.TickCount())
	assert.Equal(t, 1, ticks)
}

func TestBaseSystem_TickRateClears(t *testing.T) {
	n := NewBaseSystem()
	n.SetTickRate(100 * time.Millisecond)
	n.SetSchedule(schedule.NewDuration(0))

	assert.Equal(t, 0.0, n.TickRate().Seconds())

	n.Activate()
	time.Sleep(120 * time.Millisecond)
	n.Deactivate()
	for n.Stats().IsTicking {
		time.Sleep(50 * time.Millisecond)
	}

	assert.Less(t, uint(1200), n.TickCount()) // Ticks very fast
}

func TestBaseSystem_TickRateUpdatesTicker(t *testing.T) {
	n := NewBaseSystem()
	n.SetTickRate(100 * time.Millisecond)
	ticks := 0
	n.Init(func(_ context.Context) {
		ticks++
	})
	assert.Equal(t, 100*time.Millisecond, n.TickRate())
	now := time.Now()

	n.Activate()
	time.Sleep(315 * time.Millisecond) // 3x
	n.Deactivate()
	for n.Stats().IsTicking {
		time.Sleep(50 * time.Millisecond)
	}
	assert.InDelta(t, uint(3), n.TickCount(), 0)

	n.SetTickRate(10 * time.Millisecond)
	n.Activate()
	time.Sleep(315 * time.Millisecond) // 30x
	n.Deactivate()
	for n.Stats().IsTicking {
		time.Sleep(50 * time.Millisecond)
	}

	assert.InDelta(t, uint(33), n.TickCount(), 2)
	assert.True(t, n.lastCompletedTick.Start.After(now))
	assert.InDelta(t, 10*time.Millisecond.Seconds(), n.lastCompletedTick.Stop.Sub(n.lastCompletedTick.Start).Seconds(), 0.05)
	assert.InDelta(t, 2*time.Millisecond.Seconds(), n.Uptime().Seconds(), 0.1)
}

func TestBaseSystem_Callbacks(t *testing.T) {
	n := NewBaseSystem()
	n.SetTickRate(100 * time.Millisecond)
	m := sync.Mutex{}
	pre := 0
	post := 0
	teardown := 0
	n.AddPreTickCallback(func(_ context.Context) {
		m.Lock()
		pre++
		m.Unlock()
	})
	n.AddPostTickCallback(func(_ context.Context) {
		m.Lock()
		post++
		m.Unlock()
	})
	n.SetTeardownCallback(func() {
		m.Lock()
		teardown++
		m.Unlock()
	})
	n.Init(func(_ context.Context) {})

	n.Activate()
	time.Sleep(330 * time.Millisecond) // 3x + buffer
	n.Deactivate()
	for n.Stats().IsTicking {
		time.Sleep(50 * time.Millisecond)
	}

	m.Lock()
	assert.Equal(t, 3, pre)
	assert.Equal(t, 3, post)
	assert.Equal(t, 1, teardown)
	m.Unlock()
}

func TestBaseSystem_Stats(t *testing.T) {
	n := NewBaseSystem()
	n.SetTickRate(100 * time.Millisecond)
	ticks := 0
	n.Init(func(_ context.Context) {
		ticks++
		time.Sleep(10 * time.Millisecond)
	})
	assert.Equal(t, 100*time.Millisecond, n.TickRate())
	now := time.Now()
	n.Activate()
	time.Sleep(315 * time.Millisecond) // 3x
	stats := n.Stats()

	assert.True(t, stats.Active)
	assert.True(t, stats.IsTicking)
	n.Deactivate()
	for n.Stats().IsTicking {
		time.Sleep(50 * time.Millisecond)
	}

	stats = n.Stats()

	assert.False(t, stats.Active)
	assert.False(t, stats.IsTicking)
	assert.Equal(t, 100*time.Millisecond.Seconds(), stats.TickRate.Seconds())
	assert.InDelta(t, uint(3), stats.TickCount, 0)
	assert.True(t, stats.LastCompletedTick.Start.After(now))
	assert.InDelta(t, 10*time.Millisecond.Seconds(), stats.LastCompletedTick.Stop.Sub(stats.LastCompletedTick.Start).Seconds(), 0.05)
	assert.InDelta(t, 2*time.Millisecond.Seconds(), stats.Uptime.Seconds(), 0.1)
}

type MyTestSystem struct {
	*BaseSystem
	Ticks int
}

func (sys *MyTestSystem) Update(_ context.Context) {
	sys.Ticks++
	sys.SetTickResult(ResultSuccess)
}

func TestBaseSystem_Integrates(t *testing.T) {
	base := NewBaseSystem()
	n := MyTestSystem{
		BaseSystem: base,
		Ticks:      0,
	}
	assert.Equal(t, n.Name(), base.Name())
	assert.Equal(t, n.BaseSystem, base)
	assert.Equal(t, n.BaseSystem, n.base())
	n.SetTickRate(100 * time.Millisecond)
	n.Init(n.Update)
	assert.Equal(t, 100*time.Millisecond, n.TickRate())
	n.Activate()
	time.Sleep(550 * time.Millisecond)
	n.Deactivate()
	for n.Stats().IsTicking {
		time.Sleep(50 * time.Millisecond)
	}

	assert.Equal(t, 5, n.Ticks)
}

func TestBaseSystem_TryActive(t *testing.T) {
	base := NewBaseSystem()
	n := MyTestSystem{
		BaseSystem: base,
		Ticks:      0,
	}
	n.mutex.Lock()
	tt := time.Now()
	active, err := n.TryActive()
	assert.ErrorIs(t, err, ErrorWriteLock)
	assert.False(t, active)
	assert.Greater(t, time.Since(tt), 450*time.Millisecond)

	n.mutex.Unlock()
	tt = time.Now()
	active, err = n.TryActive()
	assert.NotErrorIs(t, err, ErrorWriteLock)
	assert.False(t, active)
	assert.Less(t, time.Since(tt), 450*time.Millisecond)

	n.Activate()
	tt = time.Now()
	active, err = n.TryActive()
	assert.NotErrorIs(t, err, ErrorWriteLock)
	assert.True(t, active)
	assert.Less(t, time.Since(tt), 450*time.Millisecond)
}

func TestBaseSystem_SetTickResult(t *testing.T) {
	base := NewBaseSystem()
	n := MyTestSystem{
		BaseSystem: base,
		Ticks:      0,
	}
	n.Init(n.Update)
	n.SetTickResult(ResultSuccess)
	assert.Nil(t, n.inProgressTick)
	assert.Nil(t, n.lastCompletedTick)
	n.Tick(Immediate)
	assert.Equal(t, n.lastCompletedTick.Result, ResultSuccess)
}
