package syncer

import (
	"context"
	"errors"
	"mi-noticiero/internal/domain"
	"mi-noticiero/internal/sources"
	"mi-noticiero/internal/store"
	"sync"
	"time"
)

type Clock interface {
	Now() time.Time
	After(time.Duration) <-chan time.Time
}
type RealClock struct{}

func (RealClock) Now() time.Time                         { return time.Now().UTC() }
func (RealClock) After(d time.Duration) <-chan time.Time { return time.After(d) }

type Event struct {
	Revision uint64    `json:"revision"`
	Kind     string    `json:"kind"`
	SourceID domain.ID `json:"sourceId"`
}
type Sink interface{ Publish(Event) }
type Scheduler struct {
	db          *store.DB
	registry    *sources.Registry
	clock       Clock
	sink        Sink
	mu          sync.Mutex
	ctx         context.Context
	cancel      context.CancelFunc
	active      map[domain.ID]context.CancelFunc
	last        map[domain.ID]time.Time
	failures    map[domain.ID]int
	versions    map[domain.ID]uint64
	pending     map[domain.ID]bool
	lastTrigger time.Time
	revision    uint64
	closed      bool
	wg          sync.WaitGroup
	sem         chan struct{}
}

func New(db *store.DB, r *sources.Registry, c Clock, sink Sink) *Scheduler {
	return &Scheduler{db: db, registry: r, clock: c, sink: sink, active: map[domain.ID]context.CancelFunc{}, last: map[domain.ID]time.Time{}, failures: map[domain.ID]int{}, versions: map[domain.ID]uint64{}, pending: map[domain.ID]bool{}, sem: make(chan struct{}, 4)}
}
func (s *Scheduler) Start(ctx context.Context) {
	s.mu.Lock()
	if s.ctx != nil || s.closed {
		s.mu.Unlock()
		return
	}
	s.ctx, s.cancel = context.WithCancel(ctx)
	s.wg.Add(1)
	s.mu.Unlock()
	s.trigger(true)
	go func() {
		defer s.wg.Done()
		for {
			select {
			case <-s.ctx.Done():
				return
			case <-s.clock.After(10 * time.Minute):
				s.trigger(true)
			}
		}
	}()
}
func (s *Scheduler) Focus() { s.trigger(false) }

// Reconfigure invalidates work for old configuration while preserving provider throttles.
func (s *Scheduler) Reconfigure(ctx context.Context, ids []domain.ID) error {
	s.mu.Lock()
	for _, id := range ids {
		s.versions[id]++
		delete(s.last, id)
		delete(s.failures, id)
		if cancel, ok := s.active[id]; ok {
			s.pending[id] = true
			cancel()
		}
	}
	s.mu.Unlock()
	statuses, err := s.db.GetStatuses(ctx)
	if err != nil {
		return err
	}
	wanted := map[domain.ID]bool{}
	for _, id := range ids {
		wanted[id] = true
	}
	for _, status := range statuses {
		if wanted[status.SourceID] && status.ErrorCode != "http_429" {
			status.NextAttemptAt = nil
			status.ErrorCode = ""
			if err = s.db.SetStatus(ctx, status); err != nil {
				return err
			}
		}
	}
	return s.Reload(ctx)
}
func (s *Scheduler) Reload(ctx context.Context) error {
	all, e := s.db.ListSources(ctx)
	if e != nil {
		return e
	}
	enabled := map[domain.ID]bool{}
	for _, source := range all {
		enabled[source.ID] = source.Enabled
	}
	s.mu.Lock()
	for id, cancel := range s.active {
		if !enabled[id] {
			cancel()
		}
	}
	s.mu.Unlock()
	s.trigger(true)
	return nil
}
func (s *Scheduler) trigger(force bool) {
	s.mu.Lock()
	if s.closed || s.ctx == nil {
		s.mu.Unlock()
		return
	}
	now := s.clock.Now()
	if !force && !s.lastTrigger.IsZero() && now.Sub(s.lastTrigger) < 2*time.Minute {
		s.mu.Unlock()
		return
	}
	s.lastTrigger = now
	s.mu.Unlock()
	all, e := s.db.ListSources(s.ctx)
	if e != nil {
		return
	}
	statuses, _ := s.db.GetStatuses(s.ctx)
	byID := map[domain.ID]domain.SourceStatus{}
	for _, v := range statuses {
		byID[v.SourceID] = v
	}
	for _, source := range all {
		if !source.Enabled {
			continue
		}
		adapter, ok := s.registry.Get(source.Kind)
		if !ok {
			continue
		}
		status := byID[source.ID]
		if status.NextAttemptAt != nil && now.Before(*status.NextAttemptAt) {
			continue
		}
		s.mu.Lock()
		if s.closed {
			s.mu.Unlock()
			return
		}
		_, running := s.active[source.ID]
		interval := source.MinInterval
		if interval < 2*time.Minute {
			interval = 2 * time.Minute
		}
		if source.Kind == "guardian" && interval < 10*time.Minute {
			interval = 10 * time.Minute
		}
		if running || (!s.last[source.ID].IsZero() && now.Sub(s.last[source.ID]) < interval) {
			s.mu.Unlock()
			continue
		}
		ctx, cancel := context.WithCancel(s.ctx)
		s.active[source.ID] = cancel
		s.last[source.ID] = now
		s.wg.Add(1)
		version := s.versions[source.ID]
		s.mu.Unlock()
		go s.fetch(ctx, source, adapter, status, version)
	}
}
func (s *Scheduler) fetch(ctx context.Context, source domain.Source, adapter sources.Adapter, status domain.SourceStatus, version uint64) {
	defer s.wg.Done()
	select {
	case s.sem <- struct{}{}:
	case <-ctx.Done():
		s.finish(source.ID, version, false)
		return
	}
	defer func() { <-s.sem }()
	v, _ := s.db.GetValidators(ctx, source.ID)
	result, e := adapter.Fetch(ctx, source, v)
	now := s.clock.Now()
	if e == nil {
		result.CheckedAt = now
		e = s.db.Ingest(ctx, source, result)
	}
	if ctx.Err() != nil {
		s.finish(source.ID, version, false)
		return
	}
	if e != nil {
		s.mu.Lock()
		if s.versions[source.ID] != version {
			s.mu.Unlock()
			s.finish(source.ID, version, false)
			return
		}
		s.failures[source.ID]++
		n := s.failures[source.ID]
		if n > 7 {
			n = 7
		}
		wait := time.Minute * time.Duration(1<<uint(n-1))
		if wait > time.Hour {
			wait = time.Hour
		}
		code := "fetch_failed"
		var failure *sources.FetchError
		if errors.As(e, &failure) {
			code = failure.Code
			if failure.RetryAfter > wait {
				wait = failure.RetryAfter
			}
		}
		next := now.Add(wait)
		status.SourceID = source.ID
		status.LastAttemptAt = &now
		status.NextAttemptAt = &next
		status.ErrorCode = code
		_ = s.db.SetStatus(ctx, status)
		s.mu.Unlock()
	} else {
		s.mu.Lock()
		if s.versions[source.ID] == version {
			delete(s.failures, source.ID)
		}
		s.mu.Unlock()
	}
	s.finish(source.ID, version, true)
}
func (s *Scheduler) finish(id domain.ID, version uint64, emit bool) {
	s.mu.Lock()
	if cancel, ok := s.active[id]; ok {
		cancel()
		delete(s.active, id)
	}
	emit = emit && s.versions[id] == version
	rerun := s.pending[id]
	delete(s.pending, id)
	if emit {
		s.revision++
	}
	event := Event{Revision: s.revision, Kind: "source", SourceID: id}
	sink := s.sink
	s.mu.Unlock()
	if emit && sink != nil {
		sink.Publish(event)
	}
	if rerun {
		s.trigger(true)
	}
}
func (s *Scheduler) Close() error {
	s.mu.Lock()
	s.closed = true
	if s.cancel != nil {
		s.cancel()
	}
	s.mu.Unlock()
	s.wg.Wait()
	return nil
}
