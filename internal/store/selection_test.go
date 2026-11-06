package store

import (
	"context"
	"mi-noticiero/internal/domain"
	"path/filepath"
	"testing"
	"time"
)

func TestSelectionDefaultsReclassifyCachePreserveSavedAndUserChoices(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "news.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	s := seed(t, db)
	for _, c := range []domain.Category{{ID: "mundo", Name: "Mundo"}, {ID: "custom", Name: "Custom"}} {
		if err = db.PutCategory(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	for _, source := range []domain.Source{{ID: "custom-source", PublisherID: "p2", URL: "https://custom.example/feed", Kind: "feed", Enabled: true}, {ID: "codex", PublisherID: "p3", URL: "https://github.com/openai/codex/releases.atom", Kind: "feed", Enabled: true}} {
		if err = db.PutSource(ctx, source); err != nil {
			t.Fatal(err)
		}
	}
	custom := domain.Assignment{SourceID: "custom-source", CategoryID: "custom", Rule: domain.Rule{Terms: []string{"personal"}}}
	if err = db.SetAssignment(ctx, custom); err != nil {
		t.Fatal(err)
	}
	if err = db.Ingest(ctx, s, domain.FetchResult{CheckedAt: time.Now(), Entries: []domain.Entry{
		{ExternalID: "anime", Article: domain.Article{Title: "New season", URL: "https://example.com/anime", Topics: []string{"Anime"}}},
		{ExternalID: "game", Article: domain.Article{Title: "Console sales", URL: "https://example.com/game", Topics: []string{"Games"}}},
	}}); err != nil {
		t.Fatal(err)
	}
	page, err := db.ListArticles(ctx, domain.ListQuery{})
	if err != nil {
		t.Fatal(err)
	}
	var savedID domain.ID
	for _, a := range page.Items {
		if a.Title == "Console sales" {
			savedID = a.ID
		}
	}
	if savedID == "" {
		t.Fatal("missing fixture")
	}
	if err = db.SaveArticle(ctx, savedID); err != nil {
		t.Fatal(err)
	}
	defaults := SelectionDefaults{Version: "selection-v1", Assignments: []domain.Assignment{
		{SourceID: s.ID, CategoryID: "ecuador", Rule: domain.Rule{Topics: []string{"Anime"}}},
		{SourceID: s.ID, CategoryID: "mundo", Rule: domain.Rule{Topics: []string{"Manga"}}},
		{SourceID: s.ID, CategoryID: "deleted", Rule: domain.Rule{Terms: []string{"x"}}},
		{SourceID: "custom-source", CategoryID: "custom", Rule: domain.Rule{Terms: []string{"replacement"}}},
		{SourceID: "custom-source", CategoryID: "mundo", Rule: domain.Rule{Terms: []string{"replacement"}}},
	}, DisableSources: []domain.ID{"codex"}}
	if err = db.InstallSelectionDefaults(ctx, defaults); err != nil {
		t.Fatal(err)
	}
	page, err = db.ListArticles(ctx, domain.ListQuery{CategoryID: "ecuador"})
	if err != nil || len(page.Items) != 1 || page.Items[0].Title != "New season" {
		t.Fatalf("cache not reclassified: %+v %v", page, err)
	}
	saved, err := db.GetSavedArticle(ctx, savedID)
	if err != nil || saved.Article.Title != "Console sales" {
		t.Fatalf("saved copy changed: %+v %v", saved, err)
	}
	rules, err := db.ListAssignments(ctx)
	if err != nil {
		t.Fatal(err)
	}
	added := false
	for _, a := range rules {
		if a.SourceID == "custom-source" && (a.CategoryID != "custom" || len(a.Rule.Terms) != 1 || a.Rule.Terms[0] != "personal") {
			t.Fatalf("customization overwritten: %+v", a)
		}
		if a.SourceID == s.ID && a.CategoryID == "mundo" {
			added = true
		}
		if a.CategoryID == "deleted" {
			t.Fatal("deleted category restored")
		}
	}
	if !added {
		t.Fatal("new default assignment missing")
	}
	all, err := db.ListSources(ctx)
	if err != nil {
		t.Fatal(err)
	}
	muted := false
	for _, source := range all {
		if source.ID == "codex" {
			if source.Enabled {
				t.Fatal("release source not muted")
			}
			muted = true
			source.Enabled = true
			if err = db.PutSource(ctx, source); err != nil {
				t.Fatal(err)
			}
		}
	}
	if !muted {
		t.Fatal("fixture missing")
	}
	// User changes after the migration must survive the next startup.
	if err = db.SetAssignment(ctx, domain.Assignment{SourceID: s.ID, CategoryID: "ecuador"}); err != nil {
		t.Fatal(err)
	}
	if err = db.InstallSelectionDefaults(ctx, defaults); err != nil {
		t.Fatal(err)
	}
	all, err = db.ListSources(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, source := range all {
		if source.ID == "codex" && !source.Enabled {
			t.Fatal("startup muted user-enabled releases again")
		}
	}
	page, err = db.ListArticles(ctx, domain.ListQuery{CategoryID: "ecuador"})
	if err != nil || len(page.Items) != 2 {
		t.Fatalf("startup overwrote user's cleared rule: %+v %v", page, err)
	}
}

func TestSelectionDefaultsRefreshTagsWithoutResettingRetryState(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "news.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	s := seed(t, db)
	now := time.Now().UTC()
	next := now.Add(time.Hour)
	if err = db.Ingest(ctx, s, domain.FetchResult{CheckedAt: now, Validators: domain.Validators{ETag: "old-no-tags", LastModified: "old"}}); err != nil {
		t.Fatal(err)
	}
	if err = db.SetStatus(ctx, domain.SourceStatus{SourceID: s.ID, ErrorCode: "http_429", NextAttemptAt: &next}); err != nil {
		t.Fatal(err)
	}
	if err = db.InstallSelectionDefaults(ctx, SelectionDefaults{Version: "tags-v1", Assignments: []domain.Assignment{{SourceID: s.ID, CategoryID: "ecuador", Rule: domain.Rule{Topics: []string{"Ecuador"}}}}}); err != nil {
		t.Fatal(err)
	}
	validators, err := db.GetValidators(ctx, s.ID)
	if err != nil {
		t.Fatal(err)
	}
	if validators.ETag != "" || validators.LastModified != "" {
		t.Fatalf("old validators prevent tag backfill on 304: %+v", validators)
	}
	statuses, err := db.GetStatuses(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(statuses) != 1 || statuses[0].ErrorCode != "http_429" || statuses[0].NextAttemptAt == nil || !statuses[0].NextAttemptAt.Equal(next) {
		t.Fatalf("retry state lost: %+v", statuses)
	}
}
