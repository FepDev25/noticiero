package reader

import (
	"context"
	"mi-noticiero/internal/domain"
	"mi-noticiero/internal/store"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSanitizerRemovesActiveContent(t *testing.T) {
	out, e := Sanitize(`<p onclick="evil()">Hola <strong>mundo</strong><script>evil()</script><iframe src="https://tracker"></iframe><img src="https://tracker/x"><a href="javascript:evil()">no</a><a href="/ok">sí</a></p>`, "https://example.com/")
	if e != nil {
		t.Fatal(e)
	}
	for _, bad := range []string{"script", "onclick", "iframe", "<img", "javascript:", "tracker"} {
		if strings.Contains(out, bad) {
			t.Fatalf("unsafe %s in %s", bad, out)
		}
	}
	if !strings.Contains(out, `href="https://example.com/ok"`) {
		t.Fatal(out)
	}
}
func TestReaderUsesFeedBodyBeforeNetwork(t *testing.T) {
	db, e := store.Open(filepath.Join(t.TempDir(), "news.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	ctx := context.Background()
	s := domain.Source{ID: "s", PublisherID: "p", Name: "Source", Enabled: true, URL: "https://example.com/feed"}
	db.PutSource(ctx, s)
	db.PutCategory(ctx, domain.Category{ID: "c", Name: "C"})
	db.SetAssignment(ctx, domain.Assignment{SourceID: "s", CategoryID: "c"})
	db.Ingest(ctx, s, domain.FetchResult{CheckedAt: time.Now(), Entries: []domain.Entry{{Article: domain.Article{Title: "Title", URL: "https://example.com/a", BodyHTML: "<p>Hi<script>bad()</script></p>", ContentKind: "body"}}}})
	rows, _ := db.ListArticles(ctx, domain.ListQuery{})
	r := New(db, nil, nil)
	v, e := r.Get(ctx, rows.Items[0].ID)
	if e != nil || strings.Contains(v.Article.BodyHTML, "script") {
		t.Fatalf("%+v %v", v, e)
	}
}
