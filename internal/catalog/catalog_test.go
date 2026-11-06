package catalog

import (
	"context"
	"mi-noticiero/internal/domain"
	"mi-noticiero/internal/store"
	"path/filepath"
	"testing"
)

func TestSeedDoesNotReenableUserDisabledSources(t *testing.T) {
	db, e := store.Open(filepath.Join(t.TempDir(), "n.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	ctx := context.Background()
	c := Catalog{Categories: []domain.Category{{ID: "c", Name: "C"}}, Sources: []domain.Source{{ID: "s", PublisherID: "p", URL: "https://example.com/feed", Kind: "feed", Enabled: true, Categories: []domain.ID{"c"}}}}
	if e = Seed(ctx, db, c); e != nil {
		t.Fatal(e)
	}
	sources, _ := db.ListSources(ctx)
	sources[0].Enabled = false
	db.PutSource(ctx, sources[0])
	if e = Seed(ctx, db, c); e != nil {
		t.Fatal(e)
	}
	sources, _ = db.ListSources(ctx)
	if sources[0].Enabled {
		t.Fatal("seed changed user preference")
	}
}
