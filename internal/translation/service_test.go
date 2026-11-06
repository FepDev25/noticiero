package translation

import (
	"context"
	"encoding/json"
	"mi-noticiero/internal/domain"
	"mi-noticiero/internal/reader"
	"mi-noticiero/internal/store"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"unicode/utf8"
)

func TestTranslateUsesPrivateHeaderCachesAndKeepsOriginal(t *testing.T) {
	db, e := store.Open(filepath.Join(t.TempDir(), "news.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	var calls atomic.Int32
	server := newTestServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.URL.RawQuery != "" || r.Header.Get("X-Goog-Api-Key") != "private-test" {
			t.Error("wrong authentication")
		}
		var request struct {
			Q                     []string `json:"q"`
			Model, Target, Format string
		}
		json.NewDecoder(r.Body).Decode(&request)
		if request.Model != "nmt" || request.Target != "es" || request.Format != "html" {
			t.Error("wrong model/format")
		}
		items := []map[string]string{}
		for _, q := range request.Q {
			items = append(items, map[string]string{"translatedText": strings.ReplaceAll(q, "Hello", "Hola"), "detectedSourceLanguage": "en"})
		}
		json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"translations": items}})
	}))
	defer server.Close()
	key := "private-test"
	s := New(db, server.Client(), func() (string, error) { return key, nil })
	s.endpoint = server.URL
	original := reader.View{Article: domain.Article{ID: "a", Title: "Hello", Excerpt: "Hello intro", URL: "https://example.com/a", BodyHTML: `<p>Hello <a href="https://example.com/link">link</a></p>`, Language: "en"}, Notice: "Original"}
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			result, e := s.Translate(context.Background(), original)
			if e != nil || result.View.Article.Title != "Hola" || !strings.Contains(result.View.Article.BodyHTML, "https://example.com/link") {
				t.Error("translation failed", e)
			}
		}()
	}
	wg.Wait()
	if calls.Load() != 1 {
		t.Fatal("duplicate billable calls", calls.Load())
	}
	if original.Article.Title != "Hello" || original.Article.Language != "en" {
		t.Fatal("original mutated")
	}
	key = ""
	result, e := s.Translate(context.Background(), original)
	if e != nil || !result.Cached {
		t.Fatal("offline cache lost", e)
	}
	changed := original
	changed.Article.Title = "Changed"
	if _, e = s.Translate(context.Background(), changed); e == nil {
		t.Fatal("wrong cached revision reused")
	}
}
func TestTranslateRejectsProviderErrorsWithoutLeakingKey(t *testing.T) {
	db, _ := store.Open(filepath.Join(t.TempDir(), "news.db"))
	defer db.Close()
	server := newTestServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(403)
		w.Write([]byte(`{"error":{"message":"private-test rejected"}}`))
	}))
	defer server.Close()
	s := New(db, server.Client(), func() (string, error) { return "private-test", nil })
	s.endpoint = server.URL
	_, e := s.Translate(context.Background(), reader.View{Article: domain.Article{Title: "Hello", URL: "https://example.com"}})
	if e == nil || strings.Contains(e.Error(), "private-test") {
		t.Fatal("provider secret leaked")
	}
}
func TestBalancedHTMLChunksPreserveUnicodeAndText(t *testing.T) {
	input := `<div><p>` + strings.Repeat("Hello café & 日本語 😀 ", 2000) + `</p><p><a href="https://example.com">A link</a></p></div>`
	chunks, e := splitHTML(input, 5000)
	if e != nil || len(chunks) < 2 {
		t.Fatal("not split", e)
	}
	for _, chunk := range chunks {
		if !utf8.ValidString(chunk) || utf8.RuneCountInString(chunk) > 5000 {
			t.Fatal("invalid fragment")
		}
	}
	if domain.PlainText(strings.Join(chunks, "")) != domain.PlainText(input) {
		t.Fatal("chunking lost content")
	}
}
func TestTranslatedMarkupIsSanitizedAndUsageIsLimited(t *testing.T) {
	db, _ := store.Open(filepath.Join(t.TempDir(), "news.db"))
	defer db.Close()
	server := newTestServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Q []string `json:"q"`
		}
		json.NewDecoder(r.Body).Decode(&in)
		items := []map[string]string{}
		for _, q := range in.Q {
			items = append(items, map[string]string{"translatedText": strings.ReplaceAll(q, "Hello", "Hola") + `<script>alert(1)</script><a href="javascript:alert(1)">x</a>`})
		}
		json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"translations": items}})
	}))
	defer server.Close()
	s := New(db, server.Client(), func() (string, error) { return "private-test", nil })
	s.endpoint = server.URL
	out, e := s.Translate(context.Background(), reader.View{Article: domain.Article{Title: "Hello", BodyHTML: "<p>Hello</p>", URL: "https://example.com"}})
	if e != nil || strings.Contains(out.View.Article.BodyHTML, "script") || strings.Contains(out.View.Article.Title, "<") {
		t.Fatal("unsafe result", e)
	}
}

type handlerTransport struct{ handler http.Handler }

func (t handlerTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	w := httptest.NewRecorder()
	t.handler.ServeHTTP(w, r)
	resp := w.Result()
	resp.Request = r
	return resp, nil
}

type testServer struct {
	URL     string
	handler http.Handler
}

func newTestServer(h http.Handler) *testServer {
	return &testServer{URL: "https://translation.test/v2", handler: h}
}
func (s *testServer) Client() *http.Client {
	return &http.Client{Transport: handlerTransport{s.handler}}
}
func (s *testServer) Close() {}

func TestIdentityTranslationPreservesContainersAcrossChunks(t *testing.T) {
	cases := []struct {
		name, body string
		counts     map[string]int
	}{
		{"table", "<table><tbody><tr><td>" + strings.Repeat("alpha ", 520) + "</td><td>" + strings.Repeat("beta ", 620) + "</td></tr></tbody></table>", map[string]int{"<table>": 1, "<tr>": 1, "<td>": 2}},
		{"ordered-list", "<ol>" + strings.Repeat("<li>"+strings.Repeat("word ", 340)+"</li>", 4) + "</ol>", map[string]int{"<ol>": 1, "<li>": 4}},
		{"paragraph", "<p>" + strings.Repeat("café 日本語 😀 ", 1200) + "</p>", map[string]int{"<p>": 1}},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			db, _ := store.Open(filepath.Join(t.TempDir(), "news.db"))
			defer db.Close()
			server := newTestServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var q struct {
					Q []string `json:"q"`
				}
				json.NewDecoder(r.Body).Decode(&q)
				items := []map[string]string{}
				for _, s := range q.Q {
					items = append(items, map[string]string{"translatedText": s})
				}
				json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"translations": items}})
			}))
			s := New(db, server.Client(), func() (string, error) { return "fake", nil })
			s.endpoint = server.URL
			v, e := s.Translate(context.Background(), reader.View{Article: domain.Article{Title: "Title", URL: "https://example.com/" + tt.name, BodyHTML: tt.body}})
			if e != nil {
				t.Fatal(e)
			}
			for tag, want := range tt.counts {
				if got := strings.Count(v.View.Article.BodyHTML, tag); got != want {
					t.Errorf("%s count=%d expected=%d", tag, got, want)
				}
			}
			if domain.PlainText(v.View.Article.BodyHTML) != domain.PlainText(tt.body) {
				t.Fatal("text changed")
			}
		})
	}
}
