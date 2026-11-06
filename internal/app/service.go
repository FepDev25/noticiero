package app

import (
	"context"
	"errors"
	"mi-noticiero/internal/catalog"
	"mi-noticiero/internal/config"
	"mi-noticiero/internal/domain"
	"mi-noticiero/internal/platform"
	"mi-noticiero/internal/reader"
	"mi-noticiero/internal/sources"
	"mi-noticiero/internal/store"
	"mi-noticiero/internal/syncer"
	"mi-noticiero/internal/translation"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type Bootstrap struct {
	TranslationConfigured bool                    `json:"translationConfigured"`
	TranslationKeySource  string                  `json:"translationKeySource"`
	TranslationUsage      domain.TranslationUsage `json:"translationUsage"`
	Follows               []domain.Follow         `json:"follows"`
	FeatureCategories     map[string]domain.ID    `json:"featureCategories"`
	Categories            []domain.Category       `json:"categories"`
	Sources               []domain.Source         `json:"sources"`
	Statuses              []domain.SourceStatus   `json:"statuses"`
	Assignments           []domain.Assignment     `json:"assignments"`
	Revision              uint64                  `json:"revision"`
	GuardianConfigured    bool                    `json:"guardianConfigured"`
}
type Service struct {
	newspaperMu                sync.Mutex
	newspaperToken             string
	newspaperCancel            context.CancelFunc
	newspaperTranslationToken  string
	newspaperTranslationCancel context.CancelFunc
	newspaperCancelled         map[string]time.Time
	configDir                  string
	translator                 *translation.Service
	DB                         *store.DB
	ctx                        context.Context
	cancel                     context.CancelFunc
	credentials                *config.Credentials
	reader                     *reader.Service
	runner                     *syncer.Scheduler
	client                     *http.Client
	mu                         sync.Mutex
	revision                   uint64
	onEvent                    func(syncer.Event)
	once                       sync.Once
	closeOnce                  sync.Once
	closeErr                   error
}

func New(paths platform.AppPaths, c catalog.Catalog, client *http.Client) (*Service, error) {
	if e := os.MkdirAll(paths.StateDir, 0700); e != nil {
		return nil, e
	}
	db, e := store.Open(filepath.Join(paths.DataDir, "news.db"))
	if e != nil {
		return nil, e
	}
	credentials, e := config.OpenCredentials(paths.ConfigDir)
	if e != nil {
		db.Close()
		return nil, e
	}
	ctx, cancel := context.WithCancel(context.Background())
	if e = catalog.Seed(ctx, db, c); e != nil {
		cancel()
		db.Close()
		return nil, e
	}
	if client == nil {
		client = sources.NewHTTPClient()
	}
	s := &Service{configDir: paths.ConfigDir, DB: db, ctx: ctx, cancel: cancel, credentials: credentials, client: client}
	s.translator = translation.New(db, client, s.translationKey)
	s.reader = reader.New(db, client, c.Recipes)
	s.runner = syncer.New(db, sources.NewRegistry(client, credentials, c), syncer.RealClock{}, s)
	return s, nil
}
func (s *Service) Start() {
	s.once.Do(func() {
		_, _ = s.DB.Prune(s.ctx, time.Now())
		s.runner.Start(s.ctx)
		go func() {
			ticker := time.NewTicker(24 * time.Hour)
			defer ticker.Stop()
			for {
				select {
				case <-s.ctx.Done():
					return
				case now := <-ticker.C:
					_, _ = s.DB.Prune(s.ctx, now)
				}
			}
		}()
	})
}
func (s *Service) Focus() { s.runner.Focus() }
func (s *Service) Close() error {
	s.closeOnce.Do(func() { s.cancel(); _ = s.runner.Close(); s.closeErr = s.DB.Close() })
	return s.closeErr
}
func (s *Service) SetEventHandler(fn func(syncer.Event)) { s.mu.Lock(); s.onEvent = fn; s.mu.Unlock() }
func (s *Service) Publish(event syncer.Event) {
	s.mu.Lock()
	s.revision++
	event.Revision = s.revision
	fn := s.onEvent
	s.mu.Unlock()
	if fn != nil {
		fn(event)
	}
}
func (s *Service) changed() { s.Publish(syncer.Event{Kind: "preferences"}) }
func (s *Service) Bootstrap() (Bootstrap, error) {
	categories, e := s.DB.ListCategories(s.ctx)
	if e != nil {
		return Bootstrap{}, e
	}
	sourceList, e := s.DB.ListSources(s.ctx)
	if e != nil {
		return Bootstrap{}, e
	}
	statuses, e := s.DB.GetStatuses(s.ctx)
	if e != nil {
		return Bootstrap{}, e
	}
	assignments, e := s.DB.ListAssignments(s.ctx)
	if e != nil {
		return Bootstrap{}, e
	}
	key, _ := s.credentials.Get("guardian")
	s.mu.Lock()
	rev := s.revision
	s.mu.Unlock()
	follows, e := s.DB.ListFollows(s.ctx)
	if e != nil {
		return Bootstrap{}, e
	}
	roles, e := s.DB.FeatureCategories(s.ctx)
	if e != nil {
		return Bootstrap{}, e
	}
	googleKey, keySource, _ := s.translationConfig()
	usage, e := s.DB.TranslationUsage(s.ctx, time.Now())
	if e != nil {
		return Bootstrap{}, e
	}
	return Bootstrap{TranslationConfigured: googleKey != "", TranslationKeySource: keySource, TranslationUsage: usage, Categories: categories, Sources: sourceList, Statuses: statuses, Assignments: assignments, Revision: rev, GuardianConfigured: key != "", Follows: follows, FeatureCategories: roles}, nil
}
func (s *Service) ListArticles(q domain.ListQuery) (domain.ArticlePage, error) {
	return s.DB.ListArticles(s.ctx, q)
}
func (s *Service) GetArticle(id domain.ID, fromSaved bool) (reader.View, error) {
	if fromSaved {
		return s.reader.GetSaved(s.ctx, id)
	}
	return s.reader.Get(s.ctx, id)
}
func (s *Service) SaveArticle(id domain.ID) error {
	e := s.DB.SaveArticle(s.ctx, id)
	if e == nil {
		s.changed()
	}
	return e
}
func (s *Service) UnsaveArticle(id domain.ID) error {
	e := s.DB.UnsaveArticle(s.ctx, id)
	if e == nil {
		s.changed()
	}
	return e
}
func (s *Service) OpenOriginal(id domain.ID, saved bool) error {
	raw := ""
	if saved {
		a, e := s.DB.GetSavedArticle(s.ctx, id)
		if e != nil {
			return e
		}
		raw = a.Article.URL
	} else {
		a, e := s.DB.GetArticle(s.ctx, id)
		if e != nil {
			return e
		}
		raw = a.URL
	}
	return platform.OpenOriginal(raw)
}
func (s *Service) PutCategory(c domain.Category) (domain.Category, error) {
	all, e := s.DB.ListCategories(s.ctx)
	if e != nil {
		return c, e
	}
	if c.ID == "" {
		c.ID = domain.NewID()
		for _, other := range all {
			if other.Rank >= c.Rank {
				c.Rank = other.Rank + 1
			}
		}
	}
	if e = s.DB.PutCategory(s.ctx, c); e != nil {
		return c, e
	}
	s.changed()
	return c, nil
}
func (s *Service) DeleteCategory(id domain.ID) error {
	e := s.DB.DeleteCategory(s.ctx, id)
	if e == nil {
		s.changed()
	}
	return e
}
func (s *Service) SetSourceEnabled(id domain.ID, enabled bool) error {
	all, e := s.DB.ListSources(s.ctx)
	if e != nil {
		return e
	}
	for _, source := range all {
		if source.ID == id {
			source.Enabled = enabled
			if e = s.DB.PutSource(s.ctx, source); e != nil {
				return e
			}
			if e = s.runner.Reconfigure(s.ctx, []domain.ID{id}); e != nil {
				return e
			}
			s.changed()
			return nil
		}
	}
	return errors.New("fuente no encontrada")
}
func (s *Service) SetAssignment(a domain.Assignment) error {
	e := s.DB.SetAssignment(s.ctx, a)
	if e == nil {
		s.changed()
	}
	return e
}
func (s *Service) RemoveAssignment(sourceID, categoryID domain.ID) error {
	e := s.DB.RemoveAssignment(s.ctx, sourceID, categoryID)
	if e == nil {
		s.changed()
	}
	return e
}
func (s *Service) DiscoverFeeds(raw string) ([]sources.DiscoveredFeed, error) {
	return sources.Discover(s.ctx, s.client, raw)
}
func (s *Service) AddFeed(raw string, categoryID domain.ID) (domain.Source, error) {
	u, e := domain.CanonicalURL(raw)
	if e != nil {
		return domain.Source{}, e
	}
	if _, e = sources.NewFeedAdapter(s.client).Fetch(s.ctx, domain.Source{URL: u}, domain.Validators{}); e != nil {
		return domain.Source{}, e
	}
	host, _ := http.NewRequest(http.MethodGet, u, nil)
	all, _ := s.DB.ListSources(s.ctx)
	for _, source := range all {
		if source.URL == u {
			if e = s.SetAssignment(domain.Assignment{SourceID: source.ID, CategoryID: categoryID}); e != nil {
				return source, e
			}
			if !source.Enabled {
				if e = s.SetSourceEnabled(source.ID, true); e != nil {
					return source, e
				}
				source.Enabled = true
			}
			return source, nil
		}
	}
	source := domain.Source{ID: domain.NewID(), PublisherID: domain.ID(host.URL.Hostname()), Name: host.URL.Hostname(), URL: u, Kind: "feed", Enabled: true, Verified: true, Note: "Canal comprobado al agregarlo; cobertura editorial sin evaluar"}
	if e = s.DB.PutSource(s.ctx, source); e != nil {
		return source, e
	}
	if e = s.SetAssignment(domain.Assignment{SourceID: source.ID, CategoryID: categoryID}); e != nil {
		return source, e
	}
	_ = s.runner.Reload(s.ctx)
	s.changed()
	return source, nil
}
func (s *Service) SetCredential(ref, value string) error {
	if e := s.credentials.Set(ref, strings.TrimSpace(value)); e != nil {
		return e
	}
	all, e := s.DB.ListSources(s.ctx)
	if e != nil {
		return e
	}
	ids := []domain.ID{}
	for _, source := range all {
		if source.CredentialRef == ref {
			ids = append(ids, source.ID)
		}
	}
	if e = s.runner.Reconfigure(s.ctx, ids); e != nil {
		return e
	}
	s.changed()
	return nil
}
func (s *Service) DeleteCredential(ref string) error { return s.SetCredential(ref, "") }
