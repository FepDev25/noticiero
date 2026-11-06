package store

import (
	"context"
	"fmt"
	"mi-noticiero/internal/domain"
	"testing"
	"time"
)

func TestNewspaperCandidateBudgetDoesNotStarveOtherSelectedSections(t *testing.T) {
	db, _ := testDB(t)
	ctx := context.Background()
	s := seed(t, db)
	now := time.Now()
	entries := []domain.Entry{}
	for n := 0; n < 20; n++ {
		entries = append(entries, domain.Entry{ExternalID: fmt.Sprint(n), Article: domain.Article{Title: fmt.Sprint(n), URL: fmt.Sprintf("https://example.com/ec/%d", n)}})
	}
	if e := db.Ingest(ctx, s, domain.FetchResult{CheckedAt: now, Entries: entries}); e != nil {
		t.Fatal(e)
	}
	db.PutCategory(ctx, domain.Category{ID: "world", Name: "Mundo", Rank: 1})
	other := s
	other.ID = "world-source"
	other.PublisherID = "world-publisher"
	db.PutSource(ctx, other)
	db.SetAssignment(ctx, domain.Assignment{SourceID: other.ID, CategoryID: "world"})
	db.Ingest(ctx, other, domain.FetchResult{CheckedAt: now, Entries: []domain.Entry{{Article: domain.Article{Title: "World", URL: "https://example.com/world-story"}}}})
	got, e := db.NewspaperCandidates(ctx, domain.NewspaperSelection{CategoryIDs: []domain.ID{"ecuador", "world"}}, 4)
	if e != nil {
		t.Fatal(e)
	}
	found := false
	for _, c := range got {
		found = found || c.Article.Title == "World"
	}
	if !found {
		t.Fatal("busy first category starved another selected section")
	}
}

func TestEditionSurvivesPruneUpdatesAndRestart(t *testing.T) {
	db, path := testDB(t)
	ctx := context.Background()
	s := seed(t, db)
	id := ingest(t, db, s, "Original", "<p>Texto original completo.</p>", time.Now())
	a, _ := db.GetArticle(ctx, id)
	edition := domain.NewspaperEdition{ID: "edition", Title: "Edición", CreatedAt: time.Now().UTC(), Items: []domain.NewspaperItem{{Article: a, SourceName: s.Name, Section: "Ecuador", ImageKey: "image", ContentHash: domain.ArticleContentHash(a)}}}
	image := domain.NewspaperImage{Key: "image", DataURL: "data:image/png;base64,aGVsbG8=", Width: 800, Height: 500}
	if e := db.PutEdition(ctx, edition, []domain.NewspaperImage{image}); e != nil {
		t.Fatal(e)
	}
	if e := db.KeepEdition(ctx, edition.ID, true); e != nil {
		t.Fatal(e)
	}
	ingest(t, db, s, "Modificado", "<p>Texto distinto.</p>", time.Now())
	db.DeleteCategory(ctx, "ecuador")
	db.Prune(ctx, time.Now().Add(40*24*time.Hour))
	db.Close()
	reopened, e := Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer reopened.Close()
	got, e := reopened.GetEdition(ctx, "edition")
	if e != nil || !got.Kept || got.Items[0].Article.Title != "Original" || got.Items[0].Section != "Ecuador" {
		t.Fatalf("%+v %v", got, e)
	}
	img, e := reopened.EditionImage(ctx, "edition", "image")
	if e != nil || img.DataURL != image.DataURL {
		t.Fatal(img, e)
	}
	if e = reopened.SaveEditionArticle(ctx, "edition", id); e != nil {
		t.Fatal(e)
	}
	saved, e := reopened.GetSavedArticle(ctx, id)
	if e != nil || saved.Article.Title != "Original" {
		t.Fatal(saved, e)
	}
}

func TestEditionRetentionPreservesKeptAndSharedImages(t *testing.T) {
	db, _ := testDB(t)
	ctx := context.Background()
	now := time.Now().UTC()
	for n := 0; n < 6; n++ {
		id := domain.ID(string(rune('a' + n)))
		e := domain.NewspaperEdition{ID: id, CreatedAt: now.Add(time.Duration(n) * time.Minute), Kept: n == 0, Items: []domain.NewspaperItem{{Article: domain.Article{ID: "story", Title: "A", BodyHTML: "<p>Body</p>"}, ImageKey: "shared"}}}
		if err := db.PutEdition(ctx, e, []domain.NewspaperImage{{Key: "shared", DataURL: "data:image/png;base64,eA=="}}); err != nil {
			t.Fatal(err)
		}
	}
	list, e := db.ListEditions(ctx)
	if e != nil || len(list) != 4 {
		t.Fatal(list, e)
	}
	if _, e = db.GetEdition(ctx, "b"); e == nil {
		t.Fatal("old unkept edition survived")
	}
	if e = db.DeleteEdition(ctx, "a"); e != nil {
		t.Fatal(e)
	}
	if _, e = db.EditionImage(ctx, "f", "shared"); e != nil {
		t.Fatal("shared image lost", e)
	}
	for _, id := range []domain.ID{"d", "e", "f"} {
		if e = db.DeleteEdition(ctx, id); e != nil {
			t.Fatal(e)
		}
	}
	db.mu.Lock()
	rows, e := db.sql.Query("SELECT key FROM newspaper_images")
	db.mu.Unlock()
	if e != nil || len(rows) != 0 {
		t.Fatal(rows, e)
	}
}

func TestNewspaperSelectionIsUnionAndDeduplicated(t *testing.T) {
	db, _ := testDB(t)
	ctx := context.Background()
	s := seed(t, db)
	now := time.Now()
	ingest(t, db, s, "Ecuador", "<p>Body</p>", now)
	s2 := s
	s2.ID = "bbc"
	s2.PublisherID = "bbc"
	s2.Name = "BBC"
	db.PutSource(ctx, s2)
	db.PutCategory(ctx, domain.Category{ID: "world", Name: "Mundo", Rank: 1})
	db.SetAssignment(ctx, domain.Assignment{SourceID: s2.ID, CategoryID: "world"})
	db.Ingest(ctx, s2, domain.FetchResult{CheckedAt: now, Entries: []domain.Entry{{Article: domain.Article{Title: "World", URL: "https://example.com/world", BodyHTML: "<p>World</p>", ContentKind: "body"}}}})
	rows, e := db.NewspaperCandidates(ctx, domain.NewspaperSelection{CategoryIDs: []domain.ID{"ecuador"}, SourceIDs: []domain.ID{"bbc", "s"}}, 20)
	if e != nil || len(rows) != 2 || rows[0].Article.Title != "Ecuador" {
		t.Fatal(rows, e)
	}
	s2.Enabled = false
	db.PutSource(ctx, s2)
	rows, e = db.NewspaperCandidates(ctx, domain.NewspaperSelection{CategoryIDs: []domain.ID{"ecuador"}, SourceIDs: []domain.ID{"bbc"}}, 20)
	if e != nil || len(rows) != 1 {
		t.Fatal(rows, e)
	}
}

func TestEditionImageMustBelongToRequestedEdition(t *testing.T) {
	db, _ := testDB(t)
	ctx := context.Background()
	a := domain.NewspaperEdition{ID: "a", Items: []domain.NewspaperItem{{Article: domain.Article{ID: "x"}, ImageKey: "photo"}}}
	if e := db.PutEdition(ctx, a, []domain.NewspaperImage{{Key: "photo", DataURL: "data:image/jpeg;base64,eA=="}}); e != nil {
		t.Fatal(e)
	}
	b := a
	b.ID = "b"
	b.Items[0].ImageKey = ""
	if e := db.PutEdition(ctx, b, nil); e != nil {
		t.Fatal(e)
	}
	if _, e := db.EditionImage(ctx, "b", "photo"); e == nil {
		t.Fatal("image leaked into unrelated edition")
	}
	if e := db.PutEdition(ctx, a, nil); e == nil {
		t.Fatal("edition can be overwritten")
	}
}

func TestUnkeepingEditionsImmediatelyAppliesRetention(t *testing.T) {
	db, _ := testDB(t)
	ctx := context.Background()
	now := time.Now()
	for n := 0; n < 6; n++ {
		id := domain.ID(fmt.Sprint(n))
		e := domain.NewspaperEdition{ID: id, CreatedAt: now.Add(time.Duration(n) * time.Minute), Kept: true, Items: []domain.NewspaperItem{{Article: domain.Article{ID: "story"}, ImageKey: string(id)}}}
		if err := db.PutEdition(ctx, e, []domain.NewspaperImage{{Key: string(id), DataURL: "data:image/png;base64,eA=="}}); err != nil {
			t.Fatal(err)
		}
	}
	for n := 0; n < 6; n++ {
		if e := db.KeepEdition(ctx, domain.ID(fmt.Sprint(n)), false); e != nil {
			t.Fatal(e)
		}
	}
	list, e := db.ListEditions(ctx)
	if e != nil || len(list) != 3 {
		t.Fatalf("retained %d unkept editions: %v", len(list), e)
	}
	if _, e = db.GetEdition(ctx, "0"); e == nil {
		t.Fatal("old edition remained")
	}
	db.mu.Lock()
	rows, e := db.sql.Query("SELECT key FROM newspaper_images")
	db.mu.Unlock()
	if e != nil || len(rows) != 3 {
		t.Fatal("orphan images", rows, e)
	}
}
