package hamirror

import (
	"sync"
)

// Change says what moved in the store. Registry is true when the registries
// were re-read, which may have changed anything; Entities lists the entities
// whose state changed.
type Change struct {
	Registry bool
	Entities []string
}

// Store holds the latest registries and states. The WebSocket connector feeds
// it; the controllers read it. It is the seam the controller tests replace
// Home Assistant at.
type Store struct {
	mu        sync.RWMutex
	registry  *Registry
	states    map[string]State
	connected bool
	listeners []func(Change)
}

// NewStore returns an empty, disconnected store.
func NewStore() *Store {
	return &Store{states: map[string]State{}}
}

// OnChange registers fn to be told of every change. fn runs on the writer's
// goroutine, which for the connector is the WebSocket read loop: it must
// return quickly and must not call back into the connection.
func (s *Store) OnChange(fn func(Change)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.listeners = append(s.listeners, fn)
}

// Registry returns the registries and whether they come from a live
// connection. A nil registry means none was ever read.
func (s *Store) Registry() (*Registry, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.registry, s.connected
}

// State returns an entity's state.
func (s *Store) State(entityID string) (State, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	state, ok := s.states[entityID]
	return state, ok
}

// Connected reports whether the store follows a live connection.
func (s *Store) Connected() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.connected
}

// Replace installs freshly read registries and states and marks the store
// connected. A state already held that is newer than the one read, because
// its event arrived while the list was in flight, is kept.
func (s *Store) Replace(registry *Registry, states []State) {
	s.mu.Lock()
	next := make(map[string]State, len(states))
	for _, state := range states {
		if held, ok := s.states[state.EntityID]; ok && held.LastUpdated > state.LastUpdated {
			state = held
		}
		next[state.EntityID] = state
	}
	s.registry = registry
	s.states = next
	s.connected = true
	listeners := s.listeners
	s.mu.Unlock()
	notify(listeners, Change{Registry: true})
}

// SetRegistry installs re-read registries, keeping the states.
func (s *Store) SetRegistry(registry *Registry) {
	s.mu.Lock()
	s.registry = registry
	s.connected = true
	listeners := s.listeners
	s.mu.Unlock()
	notify(listeners, Change{Registry: true})
}

// SetState records a state_changed event. A nil state means Home Assistant
// removed the entity.
func (s *Store) SetState(entityID string, state *State) {
	s.mu.Lock()
	if state == nil {
		delete(s.states, entityID)
	} else {
		s.states[entityID] = *state
	}
	listeners := s.listeners
	s.mu.Unlock()
	notify(listeners, Change{Entities: []string{entityID}})
}

// SetDisconnected marks the store as following no connection. The registries
// and states stay, so status keeps the last known values, but nothing is
// deleted on their strength.
func (s *Store) SetDisconnected() {
	s.mu.Lock()
	s.connected = false
	listeners := s.listeners
	s.mu.Unlock()
	notify(listeners, Change{Registry: true})
}

func notify(listeners []func(Change), change Change) {
	for _, fn := range listeners {
		fn(change)
	}
}
