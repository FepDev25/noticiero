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

func TestSeedRepairsKnownLegacyURLsWithoutResettingPreferences(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(filepath.Join(t.TempDir(), "news.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	oldURL := "https://www.eluniverso.com/arc/outboundfeeds/rss-subsection/noticias/politica?outputType=xml"
	newURL := "https://www.eluniverso.com/arc/outboundfeeds/rss/category/politica/?website=el-universo&sort=first_publish_date:desc&outputType=xml"
	c := Catalog{Categories: []domain.Category{{ID: "c", Name: "Mi categoría"}}, Sources: []domain.Source{{ID: "universo-politica", PublisherID: "eluniverso", Name: "Mi fuente", URL: oldURL, Kind: "feed", Enabled: false, Categories: []domain.ID{"c"}}}}
	if err = Seed(ctx, db, c); err != nil {
		t.Fatal(err)
	}
	rule := domain.Assignment{SourceID: "universo-politica", CategoryID: "c", Rule: domain.Rule{Terms: []string{"Asamblea"}}}
	if err = db.SetAssignment(ctx, rule); err != nil {
		t.Fatal(err)
	}
	c.Sources[0].URL = newURL
	c.Sources[0].Enabled = true
	c.Sources[0].Name = "Nombre del catálogo"
	if err = Seed(ctx, db, c); err != nil {
		t.Fatal(err)
	}
	all, err := db.ListSources(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 1 || all[0].URL != newURL || all[0].Enabled || all[0].Name != "Mi fuente" {
		t.Fatalf("migration lost preferences or did not repair URL: %+v", all)
	}
	rules, err := db.ListAssignments(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(rules) != 1 || len(rules[0].Rule.Terms) != 1 || rules[0].Rule.Terms[0] != "Asamblea" {
		t.Fatalf("rules changed: %+v", rules)
	}
	// Repeated startup must leave a user-supplied replacement alone.
	all[0].URL = "https://example.com/custom-feed"
	if err = db.PutSource(ctx, all[0]); err != nil {
		t.Fatal(err)
	}
	if err = Seed(ctx, db, c); err != nil {
		t.Fatal(err)
	}
	all, err = db.ListSources(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if all[0].URL != "https://example.com/custom-feed" {
		t.Fatal("overwrote custom URL")
	}
}
