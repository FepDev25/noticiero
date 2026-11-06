package syncer

import (
	"context"
	"mi-noticiero/internal/domain"
	"mi-noticiero/internal/sources"
	"mi-noticiero/internal/store"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type fakeClock struct {
	mu         sync.Mutex
	now        time.Time
	timers     []fakeTimer
	registered chan struct{}
}
type fakeTimer struct {
	at time.Time
	ch chan time.Time
}

func (c *fakeClock) Now() time.Time { c.mu.Lock(); defer c.mu.Unlock(); return c.now }
func (c *fakeClock) After(d time.Duration) <-chan time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	ch := make(chan time.Time, 1)
	c.timers = append(c.timers, fakeTimer{c.now.Add(d), ch})
	if c.registered != nil {
		select {
		case c.registered <- struct{}{}:
		default:
		}
	}
	return ch
}
func (c *fakeClock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
	remaining := []fakeTimer{}
	for _, timer := range c.timers {
		if !c.now.Before(timer.at) {
			timer.ch <- c.now
		} else {
			remaining = append(remaining, timer)
		}
	}
	c.timers = remaining
}

type adapterFunc func(context.Context, domain.Source, domain.Validators) (domain.FetchResult, error)

func (f adapterFunc) Fetch(c context.Context, s domain.Source, v domain.Validators) (domain.FetchResult, error) {
	return f(c, s, v)
}

type eventSink chan Event

func (s eventSink) Publish(e Event) { s <- e }
func TestFocusThresholdIsTwoMinutes(t *testing.T) {
	db, e := store.Open(filepath.Join(t.TempDir(), "news.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	db.PutSource(context.Background(), domain.Source{ID: "s", PublisherID: "p", URL: "https://example.com/", Kind: "feed", Enabled: true})
	clock := &fakeClock{now: time.Now()}
	var calls atomic.Int32
	sink := make(eventSink, 20)
	reg := &sources.Registry{}
	reg.Register("feed", adapterFunc(func(ctx context.Context, s domain.Source, v domain.Validators) (domain.FetchResult, error) {
		calls.Add(1)
		return domain.FetchResult{CheckedAt: clock.Now()}, nil
	}))
	runner := New(db, reg, clock, sink)
	runner.Start(context.Background())
	defer runner.Close()
	<-sink
	clock.advance(119 * time.Second)
	runner.Focus()
	if calls.Load() != 1 {
		t.Fatal(calls.Load())
	}
	clock.advance(time.Second)
	runner.Focus()
	<-sink
	if calls.Load() != 2 {
		t.Fatal(calls.Load())
	}
}
func TestConcurrentTriggersFetchSourceOnceAndShutdown(t *testing.T) {
	db, e := store.Open(filepath.Join(t.TempDir(), "news.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	db.PutSource(context.Background(), domain.Source{ID: "s", PublisherID: "p", URL: "https://example.com/", Kind: "feed", Enabled: true})
	entered := make(chan struct{}, 1)
	var calls atomic.Int32
	reg := &sources.Registry{}
	reg.Register("feed", adapterFunc(func(ctx context.Context, s domain.Source, v domain.Validators) (domain.FetchResult, error) {
		calls.Add(1)
		entered <- struct{}{}
		<-ctx.Done()
		return domain.FetchResult{}, ctx.Err()
	}))
	runner := New(db, reg, &fakeClock{now: time.Now()}, make(eventSink, 20))
	runner.Start(context.Background())
	<-entered
	runner.Focus()
	runner.Focus()
	runner.Reload(context.Background())
	if e := runner.Close(); e != nil {
		t.Fatal(e)
	}
	if calls.Load() != 1 {
		t.Fatal(calls.Load())
	}
}

func TestPeriodicUpdateIsTenMinutes(t *testing.T) {
	db, e := store.Open(filepath.Join(t.TempDir(), "db"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	db.PutSource(context.Background(), domain.Source{ID: "s", URL: "https://example.com", Kind: "feed", Enabled: true})
	clock := &fakeClock{now: time.Now(), registered: make(chan struct{}, 2)}
	var calls atomic.Int32
	reg := &sources.Registry{}
	reg.Register("feed", adapterFunc(func(ctx context.Context, s domain.Source, v domain.Validators) (domain.FetchResult, error) {
		calls.Add(1)
		return domain.FetchResult{}, nil
	}))
	sink := make(eventSink, 10)
	runner := New(db, reg, clock, sink)
	runner.Start(context.Background())
	defer runner.Close()
	<-sink
	<-clock.registered
	clock.advance(9 * time.Minute)
	if calls.Load() != 1 {
		t.Fatal(calls.Load())
	}
	clock.advance(time.Minute)
	select {
	case <-sink:
	case <-time.After(time.Second):
		t.Fatal("periodic update never ran")
	}
	if calls.Load() != 2 {
		t.Fatal(calls.Load())
	}
}
func TestSlowSourceDoesNotBlockFastSource(t *testing.T) {
	db, e := store.Open(filepath.Join(t.TempDir(), "db"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	ctx := context.Background()
	for _, id := range []domain.ID{"slow", "fast"} {
		db.PutSource(ctx, domain.Source{ID: id, URL: "https://example.com", Kind: "feed", Enabled: true})
	}
	entered := make(chan struct{}, 1)
	reg := &sources.Registry{}
	reg.Register("feed", adapterFunc(func(ctx context.Context, s domain.Source, v domain.Validators) (domain.FetchResult, error) {
		if s.ID == "slow" {
			entered <- struct{}{}
			<-ctx.Done()
			return domain.FetchResult{}, ctx.Err()
		}
		return domain.FetchResult{}, nil
	}))
	sink := make(eventSink, 10)
	runner := New(db, reg, &fakeClock{now: time.Now()}, sink)
	runner.Start(ctx)
	defer runner.Close()
	<-entered
	select {
	case event := <-sink:
		if event.SourceID != "fast" {
			t.Fatal(event)
		}
	case <-time.After(time.Second):
		t.Fatal("slow source blocked the other")
	}
}
func Test429RespectsRetryAfter(t *testing.T) {
	db, e := store.Open(filepath.Join(t.TempDir(), "db"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	db.PutSource(context.Background(), domain.Source{ID: "s", URL: "https://example.com", Kind: "feed", Enabled: true})
	clock := &fakeClock{now: time.Now()}
	var calls atomic.Int32
	reg := &sources.Registry{}
	reg.Register("feed", adapterFunc(func(ctx context.Context, s domain.Source, v domain.Validators) (domain.FetchResult, error) {
		calls.Add(1)
		return domain.FetchResult{}, &sources.FetchError{Code: "http_429", RetryAfter: 15 * time.Minute}
	}))
	sink := make(eventSink, 10)
	runner := New(db, reg, clock, sink)
	runner.Start(context.Background())
	defer runner.Close()
	<-sink
	clock.advance(10 * time.Minute)
	runner.Focus()
	if calls.Load() != 1 {
		t.Fatal("retried too soon")
	}
	clock.advance(5 * time.Minute)
	runner.Focus()
	select {
	case <-sink:
	case <-time.After(time.Second):
		t.Fatal("did not retry when eligible")
	}
	if calls.Load() != 2 {
		t.Fatal(calls.Load())
	}
}

func TestReconfigureClearsOldCredentialBackoff(t *testing.T) {
	db, e := store.Open(filepath.Join(t.TempDir(), "db"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	db.PutSource(context.Background(), domain.Source{ID: "s", URL: "https://example.com", Kind: "feed", Enabled: true})
	clock := &fakeClock{now: time.Now()}
	var configured atomic.Bool
	var calls atomic.Int32
	reg := &sources.Registry{}
	reg.Register("feed", adapterFunc(func(ctx context.Context, s domain.Source, v domain.Validators) (domain.FetchResult, error) {
		calls.Add(1)
		if !configured.Load() {
			return domain.FetchResult{}, &sources.FetchError{Code: "credential_required", RetryAfter: time.Hour}
		}
		return domain.FetchResult{}, nil
	}))
	sink := make(eventSink, 10)
	runner := New(db, reg, clock, sink)
	runner.Start(context.Background())
	defer runner.Close()
	<-sink
	configured.Store(true)
	if e = runner.Reconfigure(context.Background(), []domain.ID{"s"}); e != nil {
		t.Fatal(e)
	}
	select {
	case <-sink:
	case <-time.After(time.Second):
		t.Fatal("new credentials kept old backoff")
	}
	if calls.Load() != 2 {
		t.Fatal(calls.Load())
	}
}
func TestReconfigureKeepsProviderRetryAfter(t *testing.T) {
	db, e := store.Open(filepath.Join(t.TempDir(), "db"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	db.PutSource(context.Background(), domain.Source{ID: "s", URL: "https://example.com", Kind: "feed", Enabled: true})
	clock := &fakeClock{now: time.Now()}
	var calls atomic.Int32
	reg := &sources.Registry{}
	reg.Register("feed", adapterFunc(func(ctx context.Context, s domain.Source, v domain.Validators) (domain.FetchResult, error) {
		calls.Add(1)
		return domain.FetchResult{}, &sources.FetchError{Code: "http_429", RetryAfter: 15 * time.Minute}
	}))
	sink := make(eventSink, 10)
	runner := New(db, reg, clock, sink)
	runner.Start(context.Background())
	defer runner.Close()
	<-sink
	if e = runner.Reconfigure(context.Background(), []domain.ID{"s"}); e != nil {
		t.Fatal(e)
	}
	states, _ := db.GetStatuses(context.Background())
	if calls.Load() != 1 || len(states) != 1 || states[0].ErrorCode != "http_429" || states[0].NextAttemptAt == nil {
		t.Fatal(calls.Load(), states)
	}
}
func TestGuardianHasConservativeQuotaInterval(t *testing.T) {
	db, e := store.Open(filepath.Join(t.TempDir(), "db"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	db.PutSource(context.Background(), domain.Source{ID: "s", URL: "https://example.com", Kind: "guardian", Enabled: true})
	clock := &fakeClock{now: time.Now()}
	var calls atomic.Int32
	reg := &sources.Registry{}
	reg.Register("guardian", adapterFunc(func(ctx context.Context, s domain.Source, v domain.Validators) (domain.FetchResult, error) {
		calls.Add(1)
		return domain.FetchResult{}, nil
	}))
	sink := make(eventSink, 10)
	runner := New(db, reg, clock, sink)
	runner.Start(context.Background())
	defer runner.Close()
	<-sink
	clock.advance(2 * time.Minute)
	runner.Focus()
	if calls.Load() != 1 {
		t.Fatal("Guardian queried inside its ten-minute minimum")
	}
}
