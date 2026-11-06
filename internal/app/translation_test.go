package app

import (
	"context"
	"encoding/json"
	"io"
	"mi-noticiero/internal/domain"
	"mi-noticiero/internal/translation"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestTranslateFacadeDoesNotExposeKeyOrModifySavedSnapshot(t *testing.T) {
	t.Setenv("GOOGLE_TRANSLATE_API_KEY", "")
	s := serviceForTest(t)
	if e := s.SetCredential("google-translate", "private-test"); e != nil {
		t.Fatal(e)
	}
	s.client.Transport = fixtureTransport(func(r *http.Request) (*http.Response, error) {
		var q struct {
			Q []string `json:"q"`
		}
		json.NewDecoder(r.Body).Decode(&q)
		items := []map[string]string{}
		for _, q := range q.Q {
			items = append(items, map[string]string{"translatedText": strings.ReplaceAll(q, "Hello", "Hola")})
		}
		body, _ := json.Marshal(map[string]any{"data": map[string]any{"translations": items}})
		return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(string(body))), Request: r}, nil
	})
	s.translator = translation.New(s.DB, s.client, s.translationKey)
	ctx := context.Background()
	sources, _ := s.DB.ListSources(ctx)
	s.DB.Ingest(ctx, sources[0], domain.FetchResult{CheckedAt: time.Now(), Entries: []domain.Entry{{Article: domain.Article{Title: "Hello", URL: "https://example.com/a", BodyHTML: "<p>Hello</p>", ContentKind: "body"}}}})
	p, _ := s.ListArticles(domain.ListQuery{})
	id := p.Items[0].ID
	s.SaveArticle(id)
	out, e := s.TranslateArticle(id, true)
	if e != nil || out.View.Article.Title != "Hola" {
		t.Fatal("translation failed", e)
	}
	saved, e := s.GetArticle(id, true)
	if e != nil || saved.Article.Title != "Hello" {
		t.Fatal("snapshot changed", e)
	}
	b, _ := s.Bootstrap()
	raw, _ := json.Marshal(b)
	if !b.TranslationConfigured || strings.Contains(string(raw), "private-test") {
		t.Fatal("credential exposure or missing config")
	}
}

func TestTranslateRejectsRevisionDifferentFromVisibleReader(t *testing.T) {
	s := serviceForTest(t)
	ctx := context.Background()
	sources, _ := s.DB.ListSources(ctx)
	s.DB.Ingest(ctx, sources[0], domain.FetchResult{CheckedAt: time.Now(), Entries: []domain.Entry{{Article: domain.Article{Title: "Old", URL: "https://example.com/revision", BodyHTML: "<p>Old</p>", ContentKind: "body"}}}})
	p, _ := s.ListArticles(domain.ListQuery{})
	id := p.Items[0].ID
	view, _ := s.GetArticle(id, false)
	s.DB.SetContent(ctx, id, "<p>New</p>", "body")
	if _, e := s.TranslateArticle(id, false, view.ContentHash); e == nil {
		t.Fatal("translated a different revision")
	}
}
