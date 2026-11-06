package app

import (
	"context"
	"io"
	"mi-noticiero/internal/catalog"
	"mi-noticiero/internal/domain"
	"mi-noticiero/internal/platform"
	"mi-noticiero/internal/syncer"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func serviceForTest(t *testing.T) *Service {
	t.Helper()
	dir := t.TempDir()
	s, e := New(platform.AppPaths{DataDir: filepath.Join(dir, "data"), ConfigDir: filepath.Join(dir, "config"), StateDir: filepath.Join(dir, "state")}, catalog.Catalog{Categories: []domain.Category{{ID: "ecuador", Name: "Ecuador"}}, Sources: []domain.Source{{ID: "s", PublisherID: "p", Name: "Medio", URL: "https://example.com/feed", Kind: "feed", Enabled: true, Categories: []domain.ID{"ecuador"}}}}, &http.Client{})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { s.Close() })
	return s
}
func TestSaveUsesRequestedIDAndReadsSnapshot(t *testing.T) {
	s := serviceForTest(t)
	ctx := context.Background()
	sources, _ := s.DB.ListSources(ctx)
	s.DB.Ingest(ctx, sources[0], domain.FetchResult{CheckedAt: time.Now(), Entries: []domain.Entry{{ExternalID: "1", Article: domain.Article{Title: "Old", URL: "https://example.com/a", BodyHTML: "<p>Original</p>", ContentKind: "body"}}}})
	page, _ := s.DB.ListArticles(ctx, domain.ListQuery{})
	id := page.Items[0].ID
	if e := s.SaveArticle(id); e != nil {
		t.Fatal(e)
	}
	s.DB.SetContent(ctx, id, "<p>Modified</p>", "body")
	view, e := s.GetArticle(id, true)
	if e != nil || view.Article.BodyHTML != "<p>Original</p>" {
		t.Fatal(view, e)
	}
	s.DB.DeleteCategory(ctx, "ecuador")
	page, _ = s.ListArticles(domain.ListQuery{SavedOnly: true})
	if len(page.Items) != 1 {
		t.Fatal(page)
	}
}
func TestBootstrapDoesNotReturnCredentials(t *testing.T) {
	s := serviceForTest(t)
	if e := s.SetCredential("guardian", "private-key"); e != nil {
		t.Fatal(e)
	}
	b, e := s.Bootstrap()
	if e != nil || !b.GuardianConfigured {
		t.Fatal(b, e)
	}
}
func TestCategoryWithoutSourcesAndInvalidName(t *testing.T) {
	s := serviceForTest(t)
	if _, e := s.PutCategory(domain.Category{Name: " "}); e == nil {
		t.Fatal("empty category accepted")
	}
	c, e := s.PutCategory(domain.Category{Name: "Tenis"})
	if e != nil {
		t.Fatal(e)
	}
	p, e := s.ListArticles(domain.ListQuery{CategoryID: c.ID})
	if e != nil || len(p.Items) != 0 {
		t.Fatal(p, e)
	}
}

func TestAddingExistingDisabledFeedReactivatesIt(t *testing.T) {
	s := serviceForTest(t)
	s.client.Transport = fixtureTransport(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(`<rss><channel><title>Empty feed</title><link>https://example.com</link><description>No posts yet</description></channel></rss>`)), Request: r}, nil
	})
	if e := s.SetSourceEnabled("s", false); e != nil {
		t.Fatal(e)
	}
	added, e := s.AddFeed("https://example.com/feed", "ecuador")
	if e != nil || !added.Enabled {
		t.Fatal(added, e)
	}
	all, _ := s.DB.ListSources(context.Background())
	if !all[0].Enabled {
		t.Fatal(all)
	}
}
func TestCorrectingCredentialImmediatelyRequeriesSource(t *testing.T) {
	dir := t.TempDir()
	paths := platform.AppPaths{DataDir: filepath.Join(dir, "data"), ConfigDir: filepath.Join(dir, "config"), StateDir: filepath.Join(dir, "state")}
	client := &http.Client{Transport: fixtureTransport(func(r *http.Request) (*http.Response, error) {
		status := 200
		body := `{"response":{"status":"ok","results":[]}}`
		if r.URL.Query().Get("api-key") != "valid" {
			status = 401
			body = `{}`
		}
		return &http.Response{StatusCode: status, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
	})}
	s, e := New(paths, catalog.Catalog{Categories: []domain.Category{{ID: "c", Name: "C"}}, Sources: []domain.Source{{ID: "g", PublisherID: "guardian", Name: "Guardian", URL: "https://content.guardianapis.com/search", Kind: "guardian", Enabled: true, CredentialRef: "guardian"}}}, client)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	events := make(chan struct{}, 10)
	s.SetEventHandler(func(e syncer.Event) {
		if e.Kind == "source" {
			events <- struct{}{}
		}
	})
	if e = s.SetCredential("guardian", "invalid"); e != nil {
		t.Fatal(e)
	}
	s.Start()
	select {
	case <-events:
	case <-time.After(2 * time.Second):
		t.Fatal("initial request missing")
	}
	if e = s.SetCredential("guardian", "valid"); e != nil {
		t.Fatal(e)
	}
	select {
	case <-events:
	case <-time.After(2 * time.Second):
		t.Fatal("corrected credential retained stale backoff")
	}
	states, _ := s.DB.GetStatuses(context.Background())
	if len(states) != 1 || states[0].ErrorCode != "" || states[0].LastSuccessAt == nil {
		t.Fatal(states)
	}
}
