package go_runner

import (
	"context"
	"errors"
	"github.com/Timethor/go-runner/schedule"
	"github.com/Timethor/go-runner/sync"
	"github.com/Timethor/go-runner/uuid"
	"time"

	"github.com/viney-shih/go-lock"
)

// ErrorWriteLock is returned when a write lock cannot be acquired
var ErrorWriteLock = errors.New("system write locked")

type tickLifecycle struct {
	tickCancel context.CancelFunc
	// tickCallback is called to accomplish the main functionality the system
	tickCallback func(ctx context.Context)
	// preTickCallbacks are called before the tick callback; NOT considered when calculating tick duration
	preTickCallbacks []func(ctx context.Context)
	// postTickCallbacks are called after the tick callback; NOT considered when calculating tick duration
	postTickCallbacks []func(ctx context.Context)
	// teardownCallback is called after the system stops ticking; cleanup here
	teardownCallback func()
	// tickDone receives a timestamp at the end of every tick
	tickDone chan time.Time
}

type systemDebugging struct {
	// tickCount is the number of ticks that have executed since starting
	tickCount uint
	// lastCompletedTick contains details of the last completed tick
	lastCompletedTick *SystemTickMeta
	// inProgressTick contains details of the tick that is currently running
	inProgressTick *SystemTickMeta
	// uptime is the sum of all tickCallback durations
	uptime time.Duration
}

type systemAverages struct {
	movingValues50 [50]time.Duration
	movingValues20 [20]time.Duration
	movingValues5  [5]time.Duration
	movingIdx50    uint8
	movingIdx20    uint8
	movingIdx5     uint8
}

// BaseSystem is the base system type
type BaseSystem struct {
	systemAverages
	tickLifecycle
	systemDebugging
	// name is the name of the system
	name string
	// schedule controls when ticks fire, not always every X interval
	schedule schedule.Scheduler
	// mutex prevents configuration co-access/co-writes
	mutex lock.RWMutex
	// runCh is used to signal the system to run a tick
	runCh chan SystemTickReason
	// stopCh is used to signal the system to stop ticking
	stopCh chan struct{}
	// runnerLock ensures that the system is ticking in a single goroutine at any given time
	runnerLock *sync.Semaphore
	// active indicates whether or not the system is actively ticking; when false the system is effectively paused
	active bool
	// RunImmediately indicates whether or not the system should run immediately upon activation
	RunImmediately bool
}

// NewBaseSystem returns a newly initialized BaseSystem
func NewBaseSystem() *BaseSystem {
	return &BaseSystem{
		runnerLock:     sync.NewSemaphore(1),
		mutex:          lock.NewCASMutex(),
		RunImmediately: false,
		runCh:          make(chan SystemTickReason, 1),
		stopCh:         make(chan struct{}, 1),
		tickLifecycle: tickLifecycle{
			tickDone: make(chan time.Time, 1),
		},
		schedule: schedule.NewDuration(0),
	}
}

// NewNamedBaseSystem returns a newly initialized BaseSystem with a specified name
func NewNamedBaseSystem(name string) *BaseSystem {
	return &BaseSystem{
		name:           name,
		runnerLock:     sync.NewSemaphore(1),
		mutex:          lock.NewCASMutex(),
		RunImmediately: false,
		runCh:          make(chan SystemTickReason, 1),
		stopCh:         make(chan struct{}, 1),
		tickLifecycle: tickLifecycle{
			tickDone: make(chan time.Time, 1),
		},
		schedule: schedule.NewDuration(0),
	}
}

func (s *BaseSystem) base() baseSystem {
	return s
}

// Name returns the name of the system
func (s *BaseSystem) Name() string {
	if s.name != "" {
		return s.name
	}
	return "BaseSystem"
}

// SetName sets the name of the system
func (s *BaseSystem) SetName(name string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.name = name
}

// Init initializes the system with a function to be used as the tick callback
func (s *BaseSystem) Init(tickFunc func(ctx context.Context)) {
	s.tickCallback = tickFunc
}

// UpdateMoving updates moving averages by the time.Duration provided
func (s *systemAverages) UpdateMoving(moving time.Duration) {
	s.movingValues5[s.movingIdx5] = moving
	s.movingIdx5++
	if s.movingIdx5 > 5-1 {
		s.movingIdx5 = 0
	}
	s.movingValues20[s.movingIdx20] = moving
	s.movingIdx20++
	if s.movingIdx20 > 20-1 {
		s.movingIdx20 = 0
	}
	s.movingValues50[s.movingIdx50] = moving
	s.movingIdx50++
	if s.movingIdx50 > 50-1 {
		s.movingIdx50 = 0
	}
}

// GetAverages returns five, twenty, and fifty moving averages of tick duration
func (s *systemAverages) GetAverages() (five, twenty, fifty time.Duration) {
	t := int64(0)
	ti := int64(0)
	for _, duration := range s.movingValues5 {
		if duration != 0 {
			t += duration.Nanoseconds()
			ti++
		}
	}
	if ti != 0 {
		five = time.Duration(t / ti)
	}

	t = int64(0)
	ti = int64(0)
	for _, duration := range s.movingValues20 {
		if duration != 0 {
			t += duration.Nanoseconds()
			ti++
		}
	}
	if ti != 0 {
		twenty = time.Duration(t / ti)
	}

	t = int64(0)
	ti = int64(0)
	for _, duration := range s.movingValues50 {
		if duration != 0 {
			t += duration.Nanoseconds()
			ti++
		}
	}
	if ti != 0 {
		fifty = time.Duration(t / ti)
	}
	return
}

// Stats returns stats about the system
func (s *BaseSystem) Stats() SystemStats {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	five, twenty, fifty := s.GetAverages()
	var ipt *SystemTickMeta
	if s.inProgressTick != nil {
		ipt = &SystemTickMeta{
			UUID:     s.inProgressTick.UUID,
			Start:    s.inProgressTick.Start,
			Stop:     nil,
			Duration: time.Since(s.inProgressTick.Start),
			Type:     s.inProgressTick.Type,
			Result:   s.inProgressTick.Result,
		}
	}
	return SystemStats{
		TickRate:          s.TickRate(),
		LastCompletedTick: s.lastCompletedTick,
		InProgressTick:    ipt,
		TickCount:         s.tickCount,
		MovingAvg5:        five,
		MovingAvg20:       twenty,
		MovingAvg50:       fifty,
		Uptime:            s.uptime,
		Active:            s.active,
		IsTicking:         !s.runnerLock.HasAvailability(),
		IsRunning:         s.inProgressTick != nil,
	}
}

// Active returns true if the system is active, otherwise false
func (s *BaseSystem) Active() bool {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return s.active
}

// TryActive returns true if the system is active, otherwise false
func (s *BaseSystem) TryActive() (bool, error) {
	if s.mutex.RTryLockWithTimeout(500 * time.Millisecond) {
		defer s.mutex.RUnlock()
		return s.active, nil
	}
	return false, ErrorWriteLock
}

// StopCurrentTick stops the current tick if it is running
func (s *BaseSystem) StopCurrentTick() {
	s.SetTickResult(ResultTerminated)
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.inProgressTick != nil && s.tickCancel != nil {
		s.tickCancel()
		s.tickCancel = nil
	}
}

// Deactivate marks the system inactive and stops it from ticking automatically in the background.
// The system can be re-activated by calling the Activate method.
func (s *BaseSystem) Deactivate() {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if len(s.stopCh) == 0 {
		s.stopCh <- struct{}{}
	}
	s.active = false
}

// SetTickResult sets the result of the current tick
func (s *BaseSystem) SetTickResult(result SystemTickResult) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.inProgressTick != nil {
		s.inProgressTick.Result = result
	}
}

// Activate calls Tick repeatedly at the target TickRate. This method blocks the thread.
func (s *BaseSystem) Activate() {
	if !s.Active() {
		s.mutex.Lock()
		s.active = true
		s.mutex.Unlock()
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		if s.runnerLock.AcquireWithContext(ctx) {
			go s.startTicking()
		}
		cancel()
	}
}

func (s *BaseSystem) safeTick(trigger SystemTickReason) {
	if s.inProgressTick == nil {
		s.Tick(trigger)
	}
}

// TryTick attempts to tick the system and returns whether or not the system was able to tick
func (s *BaseSystem) TryTick(trigger SystemTickReason) bool {
	if s.schedule == nil || s.Stats().IsRunning {
		return false
	}
	dur, isDuration := s.schedule.(*schedule.Duration)
	if isDuration && dur.TickRate() == 0 {
		return false
	}
	if s.runnerLock.HasAvailability() {
		if s.inProgressTick == nil {
			go s.Tick(trigger)
			return true
		}
	} else if len(s.runCh) == 0 {
		s.runCh <- trigger
		return true
	}
	return false
}

// TryTickWithReset attempts to tick the system and resets the ticker, returning whether or not the system was able to tick
func (s *BaseSystem) TryTickWithReset(trigger SystemTickReason) bool {
	if s.schedule == nil || s.Stats().IsRunning {
		return false
	}
	dur, isDuration := s.schedule.(*schedule.Duration)
	if isDuration && dur.TickRate() == 0 {
		return false
	}
	didForce := s.TryTick(trigger)
	if didForce && isDuration {
		s.SetTickRate(s.TickRate())
	}
	return didForce
}

func (s *BaseSystem) startTicking() {
	defer s.runnerLock.Release()
	defer s.teardownFunc()
	if s.RunImmediately {
		s.safeTick(Immediate)
	}
	dur, ok := s.schedule.(*schedule.Duration)
	if ok && dur.TickRate() != 0 {
		s.SetTickRate(s.TickRate())
	}
	if s.schedule != nil && s.TickRate() != 0 {
		for {
			select {
			case <-s.stopCh:
				return
			case reason := <-s.runCh:
				s.safeTick(reason)
			case <-s.schedule.C():
				if s.Active() {
					s.safeTick(Periodic)
				}
			default:
				// Don't block
			}
			time.Sleep(10 * time.Millisecond)
		}
	} else {
		for {
			if !s.Active() {
				select { // Empty stopCh
				case <-s.stopCh:
				default:
				}
				return
			}

			s.safeTick(Periodic)
		}
	}
}

// Tick performs a single tick. This is called automatically when the System is Active, but can be called manually
// to single-step the System, regardless of the System's TickRate.
func (s *BaseSystem) Tick(trigger SystemTickReason) {
	s.mutex.Lock()
	{
		id := uuid.New()
		s.inProgressTick = &SystemTickMeta{
			UUID:  id,
			Start: time.Now(),
			Type:  trigger,
		}
	}
	var ctx context.Context
	ctx, s.tickCancel = context.WithCancel(context.Background())
	defer func() {
		if s.tickCancel != nil {
			s.tickCancel()
			s.tickCancel = nil
		}
	}()
	s.mutex.Unlock()

	s.preTickFunc(ctx)
	start := time.Now()
	s.tickFunc(ctx)
	elapsed := time.Since(start)
	s.postTickFunc(ctx)

	s.mutex.Lock()
	{
		s.UpdateMoving(elapsed)
		now := time.Now()
		s.inProgressTick.Stop = &now
		s.inProgressTick.Duration = now.Sub(s.inProgressTick.Start)
		s.tickCount++
		s.uptime += s.inProgressTick.Duration
		s.lastCompletedTick = s.inProgressTick
		s.inProgressTick = nil
	}
	s.mutex.Unlock()
	s.drainTickDone()
	s.tickLifecycle.tickDone <- time.Now()
}

func (s *BaseSystem) RunCompleteC() <-chan time.Time {
	return s.tickLifecycle.tickDone
}

// Empty so we're not blocking
func (s *BaseSystem) drainTickDone() {
	if len(s.tickLifecycle.tickDone) > 0 {
		select {
		case <-s.tickDone:
		default:
		}
	}
}

// TickRate returns the time.Duration per tick
func (s *BaseSystem) TickRate() time.Duration {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	if dur, ok := s.schedule.(*schedule.Duration); ok {
		return dur.TickRate()
	}
	if dur, ok := s.schedule.(*schedule.DurationWithErr); ok {
		return dur.TickRate()
	}
	if _, ok := s.schedule.(*schedule.NearestIntervalWithErr); ok {
		return 10 * time.Minute // This is arbitrary, and just needs to be non-zero
	}
	if _, ok := s.schedule.(*schedule.SystemTickComplete); ok {
		return 10 * time.Minute // This is arbitrary, and just needs to be non-zero
	}
	return 0
}

// SetTickRate sets the tick rate of the default duration scheduler
func (s *BaseSystem) SetTickRate(rate time.Duration) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if dur, ok := s.schedule.(*schedule.Duration); ok {
		dur.SetTickRate(rate)
	}
}

// SetSchedule sets the scheduler to use to run ticks
func (s *BaseSystem) SetSchedule(sch schedule.Scheduler) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.schedule == sch {
		return
	}
	s.schedule.Stop()
	s.schedule = sch
}

// Schedule returns the schedule currently being used
func (s *BaseSystem) Schedule() schedule.Scheduler {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return s.schedule
}

// SetPreTickCallbacks sets the set of functions to be called before a tick
func (s *BaseSystem) SetPreTickCallbacks(cbs []func(ctx context.Context)) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.preTickCallbacks = cbs
}

// SetPostTickCallbacks sets the set of functions to be called after a tick
func (s *BaseSystem) SetPostTickCallbacks(cbs []func(ctx context.Context)) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.postTickCallbacks = cbs
}

// AddPreTickCallback adds a function to be called before a tick
func (s *BaseSystem) AddPreTickCallback(cb func(ctx context.Context)) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.preTickCallbacks = append(s.preTickCallbacks, cb)
}

// AddPostTickCallback adds a function to be called after a tick
func (s *BaseSystem) AddPostTickCallback(cb func(ctx context.Context)) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.postTickCallbacks = append(s.postTickCallbacks, cb)
}

// SetTeardownCallback sets the function to be called after the system stops ticking
func (s *BaseSystem) SetTeardownCallback(fn func()) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.teardownCallback = fn
}

func (s *BaseSystem) preTickFunc(ctx context.Context) {
	s.mutex.RLock()
	ff := s.preTickCallbacks
	s.mutex.RUnlock()
	if len(ff) > 0 {
		for _, cb := range ff {
			cb(ctx)
		}
	}
}

func (s *BaseSystem) tickFunc(ctx context.Context) {
	if s.tickCallback != nil {
		s.tickCallback(ctx)
	}
}

func (s *BaseSystem) postTickFunc(ctx context.Context) {
	s.mutex.RLock()
	ff := s.postTickCallbacks
	s.mutex.RUnlock()
	if len(ff) > 0 {
		for _, cb := range ff {
			cb(ctx)
		}
	}
}

func (s *BaseSystem) teardownFunc() {
	s.mutex.RLock()
	f := s.teardownCallback
	s.mutex.RUnlock()
	if f != nil {
		f()
	}
}

// TickCount returns the number of times the system has run the tick function
func (s *BaseSystem) TickCount() uint {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return s.tickCount
}

// Uptime returns the total amount of time the system has spent ticking
func (s *BaseSystem) Uptime() time.Duration {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return s.uptime
}
