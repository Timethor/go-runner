package go_runner

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

type MyDaemonTestSystem struct {
	*BaseSystem
	Value int
	mutex sync.Mutex
}

func (sys *MyDaemonTestSystem) Init() {
	sys.mutex.Lock()
	defer sys.mutex.Unlock()
	sys.RunImmediately = true
	sys.SetTickRate(5 * time.Minute)
	sys.Value = 10
}

func (sys *MyDaemonTestSystem) Update(_ context.Context) {
	sys.mutex.Lock()
	sys.Value++
	sys.mutex.Unlock()
	time.Sleep(100 * time.Millisecond)
}

func (sys *MyDaemonTestSystem) DefaultTickRate() time.Duration {
	return 5 * time.Minute
}

func TestBaseSystemDaemon_NoDups(t *testing.T) {
	n := NewSystemsDaemon()

	s := &MyDaemonTestSystem{
		BaseSystem: NewBaseSystem(),
		Value:      0,
	}

	assert.Equal(t, n, n.AddSystem(s, false), "failed to insert initial system")
	assert.Nil(t, n.AddSystem(s, true), "failed to disallow active system dup")
	assert.Nil(t, n.AddSystem(s, false), "failed to disallow inactive system dup")

	s2 := &MyDaemonTestSystem{
		BaseSystem: NewBaseSystem(),
		Value:      0,
	}
	assert.NotNil(t, n.AddSystem(s2, false), "failed to allow same system struct, different instance")

}

func TestBaseSystemDaemon_AddsRemovesCompletes(t *testing.T) {
	n := NewSystemsDaemon()
	assert.Equal(t, 0, len(n.Systems))
	assert.Equal(t, 0, len(n.systemRemovalQueue))
	assert.Equal(t, 0, len(n.systemActivationQueue))

	s := &MyDaemonTestSystem{
		BaseSystem: NewBaseSystem(),
		Value:      0,
	}

	n.AddSystem(s, true)

	assert.Equal(t, 1, len(n.Systems))
	assert.Equal(t, 0, len(n.systemRemovalQueue))
	assert.Equal(t, 1, len(n.systemActivationQueue))
	assert.Equal(t, 10, s.Value)

	err := n.Update()
	assert.Equal(t, err, nil)
	time.Sleep(100 * time.Millisecond)

	s.mutex.Lock()
	assert.Equal(t, 11, s.Value)
	assert.True(t, s.Active())
	assert.True(t, s.Stats().IsTicking)
	assert.Equal(t, 1, len(n.Systems))
	assert.Equal(t, 0, len(n.systemRemovalQueue))
	assert.Equal(t, 0, len(n.systemActivationQueue))
	s.mutex.Unlock()

	n.RemoveSystem(s)
	time.Sleep(100 * time.Millisecond)

	s.mutex.Lock()
	assert.Equal(t, 11, s.Value)
	assert.True(t, s.Active())
	assert.True(t, s.Stats().IsTicking)
	assert.Equal(t, 1, len(n.Systems))
	assert.Equal(t, 1, len(n.systemRemovalQueue))
	assert.Equal(t, 0, len(n.systemActivationQueue))
	s.mutex.Unlock()

	go s.Tick(Immediate)
	err = n.Update()
	assert.Equal(t, err, nil)

	time.Sleep(11 * time.Millisecond)
	s.mutex.Lock()
	assert.Equal(t, 12, s.Value)
	assert.False(t, s.Active())
	assert.False(t, s.Stats().IsTicking)
	assert.True(t, s.Stats().IsRunning)
	s.mutex.Unlock()

	time.Sleep(110 * time.Millisecond)

	s.mutex.Lock()
	assert.Equal(t, 12, s.Value)
	assert.False(t, s.Active())
	assert.False(t, s.Stats().IsTicking)
	assert.False(t, s.Stats().IsRunning)
	assert.Equal(t, 0, len(n.Systems))
	assert.Equal(t, 0, len(n.systemRemovalQueue))
	assert.Equal(t, 0, len(n.systemActivationQueue))
	s.mutex.Unlock()
}
