package loadbalancer

import (
	"fmt"
	"sync"
	"sync/atomic"
)

type NoBackendAvailableError struct {
	message string
}

func (err NoBackendAvailableError) Error() string {
	return err.message
}

type BackendRegistry struct {
	allBackends    []Backend
	activeBackends []Backend
	counter        atomic.Uint64
	mu             sync.RWMutex
}

func NewBackendRegistry(backends []Backend) *BackendRegistry {
	allBackends := append([]Backend(nil), backends...)
	activeBackends := append([]Backend(nil), backends...)
	return &BackendRegistry{allBackends: allBackends, activeBackends: activeBackends}
}

func (registry *BackendRegistry) AllBackends() []Backend {
	return append([]Backend(nil), registry.allBackends...)
}

func (registry *BackendRegistry) GetNextBackend() (Backend, error) {
	registry.mu.RLock()
	defer registry.mu.RUnlock()

	if len(registry.activeBackends) == 0 {
		return Backend{}, NoBackendAvailableError{message: "No healthy backend is available"}
	}
	index := int(registry.counter.Add(1)-1) % len(registry.activeBackends)
	return registry.activeBackends[index], nil
}

func (registry *BackendRegistry) MarkUp(backend Backend) {
	registry.mu.Lock()
	defer registry.mu.Unlock()

	for _, active := range registry.activeBackends {
		if active == backend {
			return
		}
	}
	registry.activeBackends = append(registry.activeBackends, backend)
	fmt.Printf("Backend marked UP: %s\n", backend.Address())
}

func (registry *BackendRegistry) MarkDown(backend Backend) {
	registry.mu.Lock()
	defer registry.mu.Unlock()

	filtered := registry.activeBackends[:0]
	removed := false
	for _, active := range registry.activeBackends {
		if active == backend {
			removed = true
			continue
		}
		filtered = append(filtered, active)
	}
	registry.activeBackends = filtered
	if removed {
		fmt.Printf("Backend marked DOWN: %s\n", backend.Address())
	}
}
