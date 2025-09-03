package go_runner

import (
	"sync"
)

// NewSystemsDaemon creates a new deamon instance
func NewSystemsDaemon() *SystemsDaemon {

	world := &SystemsDaemon{
		systemManagement: &systemManagement{
			Systems:            make([]System, 0),
			systemRemovalQueue: make([]System, 0),
		},
	}

	return world
}

type systemManagement struct {
	Systems               []System
	systemActivationQueue []func()
	systemRemovalQueue    []System
}

// SystemsDaemon contains all the Systems that require tracking and management
type SystemsDaemon struct {
	*systemManagement
	// mutex locks access to various SystemsDaemon resources to maintain thread safety.
	// This should be locked when accessing any shared SystemsDaemon resources, like slices and maps
	mutex sync.Mutex
}

// initializeSystem calls the System's Init method, and also calls the system's BaseSystem.Init() method, if
// the system is derived from the BaseSystem.
func (w *SystemsDaemon) initializeSystem(s System) {
	if baseContainer, ok := s.(hasBaseSystem); ok {
		baseContainer.base().Init(s.Update)
	}

	if initializer, ok := s.(Initializer); ok {
		initializer.Init()
	}
}

// GetByName returns the first System with a matching name
func (w *SystemsDaemon) GetByName(name string) System {
	for _, system := range w.Systems {
		if name == system.Name() {
			return system
		}
	}
	return nil
}

// AddSystem adds a system to the world. The System will become Active on the next SystemsDaemon Update
func (w *SystemsDaemon) AddSystem(s System, activate bool) *SystemsDaemon {
	w.mutex.Lock()
	defer w.mutex.Unlock()

	isDup := false
	for _, system := range w.Systems {
		if system == s {
			isDup = true
			break
		}
	}
	if isDup {
		return nil
	}

	// make sure that we properly initialize the System
	w.initializeSystem(s)
	w.Systems = append(w.Systems, s)

	// add System to activation queue.
	// Activating the system makes it tick automatically in its own thread
	if activate {
		w.systemActivationQueue = append(w.systemActivationQueue, func() {
			s.Activate()
		})
	}

	return w
}

// RemoveSystem queues the given system for removal
func (w *SystemsDaemon) RemoveSystem(s System) *SystemsDaemon {
	w.mutex.Lock()
	defer w.mutex.Unlock()

	w.systemRemovalQueue = append(w.systemRemovalQueue, s)

	return w
}

func (w *SystemsDaemon) processSystemStartQueue() {
	w.mutex.Lock()
	defer w.mutex.Unlock()

	for _, systemStartFunc := range w.systemActivationQueue {
		systemStartFunc()
	}

	w.systemActivationQueue = nil
}

func (w *SystemsDaemon) processRemoveQueues() {
	w.mutex.Lock()
	defer w.mutex.Unlock()

	for remIdx := range w.systemRemovalQueue {
		for idx := range w.Systems {
			if w.Systems[idx] == w.systemRemovalQueue[remIdx] {
				w.Systems = append(w.Systems[:idx], w.Systems[idx+1:]...)
				w.systemRemovalQueue[remIdx].Deactivate()
				break
			}
		}
	}
	w.systemRemovalQueue = nil
}

// Update iterates through all Systems and calls the update method if the system is active
func (w *SystemsDaemon) Update() error {
	w.processSystemStartQueue()

	w.processRemoveQueues()

	return nil
}
