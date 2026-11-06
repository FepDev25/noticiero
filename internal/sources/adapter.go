package sources

import (
	"context"
	"fmt"
	"mi-noticiero/internal/domain"
	"sync"
	"time"
)

type Adapter interface {
	Fetch(context.Context, domain.Source, domain.Validators) (domain.FetchResult, error)
}
type FetchError struct {
	Code       string
	RetryAfter time.Duration
	Err        error
}

func (e *FetchError) Error() string { return fmt.Sprintf("fuente no disponible (%s)", e.Code) }
func (e *FetchError) Unwrap() error { return e.Err }

type Registry struct {
	mu       sync.RWMutex
	adapters map[domain.SourceKind]Adapter
}

func (r *Registry) Register(k domain.SourceKind, a Adapter) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.adapters == nil {
		r.adapters = map[domain.SourceKind]Adapter{}
	}
	r.adapters[k] = a
}
func (r *Registry) Get(k domain.SourceKind) (Adapter, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	a, ok := r.adapters[k]
	return a, ok
}
