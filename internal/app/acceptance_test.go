package app

import (
	"context"
	"io"
	"mi-noticiero/internal/catalog"
	"mi-noticiero/internal/domain"
	"mi-noticiero/internal/platform"
	"mi-noticiero/internal/sources"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
)

type fixtureTransport func(*http.Request) (*http.Response, error)

func (f fixtureTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestAcceptanceMorningAfternoonOffline(t *testing.T) {
	dir := t.TempDir()
	paths := platform.AppPaths{DataDir: filepath.Join(dir, "data"), ConfigDir: filepath.Join(dir, "config"), StateDir: filepath.Join(dir, "state")}
	source := domain.Source{ID: "s", PublisherID: "p", Name: "Medio de prueba", URL: "https://example.com/feed", Kind: "feed", Enabled: true, Categories: []domain.ID{"ecuador"}}
	c := catalog.Catalog{Categories: []domain.Category{{ID: "ecuador", Name: "Ecuador"}}, Sources: []domain.Source{source}}
	body := `<rss xmlns:content="http://purl.org/rss/1.0/modules/content/"><channel><item><guid>one</guid><title>Primera noticia</title><link>https://example.com/one</link><content:encoded><![CDATA[<p>Texto original</p>]]></content:encoded></item></channel></rss>`
	client := &http.Client{Transport: fixtureTransport(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
	})}
	s, e := New(paths, c, client)
	if e != nil {
		t.Fatal(e)
	}
	adapter := sources.NewFeedAdapter(client)
	morning, e := adapter.Fetch(context.Background(), source, domain.Validators{})
	if e != nil {
		t.Fatal(e)
	}
	if e = s.DB.Ingest(context.Background(), source, morning); e != nil {
		t.Fatal(e)
	}
	first, e := s.ListArticles(domain.ListQuery{})
	if e != nil || len(first.Items) != 1 {
		t.Fatal(first, e)
	}
	id := first.Items[0].ID
	if e = s.SaveArticle(id); e != nil {
		t.Fatal(e)
	}
	body = `<rss xmlns:content="http://purl.org/rss/1.0/modules/content/"><channel><item><guid>one</guid><title>Primera noticia corregida</title><link>https://example.com/one</link><content:encoded><![CDATA[<p>Texto modificado</p>]]></content:encoded></item><item><guid>two</guid><title>Segunda noticia</title><link>https://example.com/two</link><description>Extracto</description></item></channel></rss>`
	afternoon, e := adapter.Fetch(context.Background(), source, domain.Validators{})
	if e != nil {
		t.Fatal(e)
	}
	if e = s.DB.Ingest(context.Background(), source, afternoon); e != nil {
		t.Fatal(e)
	}
	second, e := s.ListArticles(domain.ListQuery{})
	if e != nil || len(second.Items) != 2 {
		t.Fatal(second, e)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	// A nil network client cannot affect the snapshot read after reopening the real database.
	s, e = New(paths, c, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	view, e := s.GetArticle(id, true)
	if e != nil || view.Article.BodyHTML != "<p>Texto original</p>" || view.Article.Title != "Primera noticia" {
		t.Fatal(view, e)
	}
}
