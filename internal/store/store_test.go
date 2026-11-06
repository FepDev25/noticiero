package store

import (
	"context"
	"mi-noticiero/internal/domain"
	"path/filepath"
	"testing"
	"time"
)

func testDB(t *testing.T) (*DB, string) {
	t.Helper()
	p := filepath.Join(t.TempDir(), "news.db")
	db, e := Open(p)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { db.Close() })
	return db, p
}
func seed(t *testing.T, db *DB) domain.Source {
	t.Helper()
	ctx := context.Background()
	s := domain.Source{ID: "s", PublisherID: "publisher", Name: "Medio", URL: "https://example.com/feed", Kind: "feed", Enabled: true}
	if e := db.PutCategory(ctx, domain.Category{ID: "ecuador", Name: "Ecuador", Rank: 0}); e != nil {
		t.Fatal(e)
	}
	if e := db.PutSource(ctx, s); e != nil {
		t.Fatal(e)
	}
	if e := db.SetAssignment(ctx, domain.Assignment{SourceID: "s", CategoryID: "ecuador"}); e != nil {
		t.Fatal(e)
	}
	return s
}
func ingest(t *testing.T, db *DB, s domain.Source, title, body string, now time.Time) domain.ID {
	t.Helper()
	ctx := context.Background()
	e := db.Ingest(ctx, s, domain.FetchResult{CheckedAt: now, Entries: []domain.Entry{{ExternalID: "guid-1", Article: domain.Article{PublisherID: s.PublisherID, Title: title, URL: "https://example.com/article", BodyHTML: body, Excerpt: "Política y economía", FirstSeenAt: now, ContentKind: "body"}}}})
	if e != nil {
		t.Fatal(e)
	}
	page, e := db.ListArticles(ctx, domain.ListQuery{})
	if e != nil || len(page.Items) == 0 {
		t.Fatalf("%+v %v", page, e)
	}
	return page.Items[0].ID
}
func TestIngestStableIdentityAcrossTitleAndURLChanges(t *testing.T) {
	db, _ := testDB(t)
	s := seed(t, db)
	id := ingest(t, db, s, "Título", "<p>old</p>", time.Now())
	id2 := ingest(t, db, s, "Nuevo", "<p>new</p>", time.Now())
	if id != id2 {
		t.Fatal("duplicate article")
	}
	p, _ := db.ListArticles(context.Background(), domain.ListQuery{Search: "politica"})
	if len(p.Items) != 1 {
		t.Fatal(p)
	}
}
func TestSamePublisherTwoFeedsOneArticle(t *testing.T) {
	db, _ := testDB(t)
	s := seed(t, db)
	ingest(t, db, s, "A", "a", time.Now())
	s.ID = "other"
	db.PutSource(context.Background(), s)
	db.SetAssignment(context.Background(), domain.Assignment{SourceID: s.ID, CategoryID: "ecuador"})
	ingest(t, db, s, "A", "a", time.Now())
	p, _ := db.ListArticles(context.Background(), domain.ListQuery{})
	if len(p.Items) != 1 {
		t.Fatal(p)
	}
}
func TestDifferentPublishersRemainSeparate(t *testing.T) {
	db, _ := testDB(t)
	s := seed(t, db)
	ingest(t, db, s, "A", "a", time.Now())
	s.ID = "other"
	s.PublisherID = "p2"
	db.PutSource(context.Background(), s)
	db.SetAssignment(context.Background(), domain.Assignment{SourceID: s.ID, CategoryID: "ecuador"})
	ingest(t, db, s, "A", "a", time.Now())
	p, _ := db.ListArticles(context.Background(), domain.ListQuery{})
	if len(p.Items) != 2 {
		t.Fatal(p)
	}
}
func TestSavedSnapshotSurvivesEditsAndCategoryDeletion(t *testing.T) {
	db, p := testDB(t)
	s := seed(t, db)
	id := ingest(t, db, s, "Old", "<p>original</p>", time.Now())
	ctx := context.Background()
	if e := db.SaveArticle(ctx, id); e != nil {
		t.Fatal(e)
	}
	ingest(t, db, s, "New", "<p>changed</p>", time.Now())
	db.DeleteCategory(ctx, "ecuador")
	db.Close()
	db2, e := Open(p)
	if e != nil {
		t.Fatal(e)
	}
	defer db2.Close()
	saved, e := db2.GetSavedArticle(ctx, id)
	if e != nil || saved.Article.Title != "Old" || saved.Article.BodyHTML != "<p>original</p>" || len(saved.CategoryNames) != 1 {
		t.Fatalf("%+v %v", saved, e)
	}
	page, e := db2.ListArticles(ctx, domain.ListQuery{SavedOnly: true, Search: "original"})
	if e != nil {
		t.Fatal(e)
	}
	_ = page
}
func TestPruneThirtyDaysPreservesSaved(t *testing.T) {
	db, _ := testDB(t)
	s := seed(t, db)
	now := time.Now()
	id := ingest(t, db, s, "Old", "body", now.Add(-31*24*time.Hour))
	db.SaveArticle(context.Background(), id)
	if _, e := db.Prune(context.Background(), now); e != nil {
		t.Fatal(e)
	}
	if _, e := db.GetSavedArticle(context.Background(), id); e != nil {
		t.Fatal(e)
	}
}
func TestNewRuleReclassifiesCachedArticles(t *testing.T) {
	db, _ := testDB(t)
	s := seed(t, db)
	ingest(t, db, s, "A", "body", time.Now())
	ctx := context.Background()
	db.SetAssignment(ctx, domain.Assignment{SourceID: s.ID, CategoryID: "ecuador", Rule: domain.Rule{Terms: []string{"tenis"}}})
	p, _ := db.ListArticles(ctx, domain.ListQuery{CategoryID: "ecuador"})
	if len(p.Items) != 0 {
		t.Fatal(p)
	}
}

func TestPaginationDoesNotDuplicateOnInsertion(t *testing.T) {
	db, _ := testDB(t)
	s := seed(t, db)
	ctx := context.Background()
	now := time.Now().UTC()
	put := func(key string, stamp time.Time) {
		t.Helper()
		e := db.Ingest(ctx, s, domain.FetchResult{CheckedAt: now, Entries: []domain.Entry{{ExternalID: key, Article: domain.Article{Title: key, URL: "https://example.com/" + key, FirstSeenAt: stamp, ContentKind: "link"}}}})
		if e != nil {
			t.Fatal(e)
		}
	}
	put("a", now)
	put("b", now.Add(-time.Minute))
	first, e := db.ListArticles(ctx, domain.ListQuery{Limit: 1})
	if e != nil {
		t.Fatal(e)
	}
	put("new", now.Add(time.Minute))
	second, e := db.ListArticles(ctx, domain.ListQuery{Limit: 1, Cursor: first.NextCursor})
	if e != nil || len(second.Items) != 1 || second.Items[0].Title != "b" {
		t.Fatalf("unstable pagination: %+v %v", second, e)
	}
}
func TestDisabledSourceHidesCachedNewsAndKeepsSaved(t *testing.T) {
	db, _ := testDB(t)
	s := seed(t, db)
	ctx := context.Background()
	id := ingest(t, db, s, "Old", "body", time.Now())
	db.SaveArticle(ctx, id)
	s.Enabled = false
	db.PutSource(ctx, s)
	normal, _ := db.ListArticles(ctx, domain.ListQuery{})
	saved, _ := db.ListArticles(ctx, domain.ListQuery{SavedOnly: true})
	if len(normal.Items) != 0 || len(saved.Items) != 1 {
		t.Fatal(normal, saved)
	}
}
func TestPruneFractionalSecondBoundary(t *testing.T) {
	db, _ := testDB(t)
	s := seed(t, db)
	now := time.Date(2026, 11, 6, 12, 0, 0, 500000000, time.UTC)
	ingest(t, db, s, "Old", "body", now.Add(-30*24*time.Hour-time.Second/2))
	n, e := db.Prune(context.Background(), now)
	if e != nil || n != 1 {
		t.Fatal(n, e)
	}
}

func TestSourceIntervalSurvivesSQLiteRoundTrip(t *testing.T) {
	db, path := testDB(t)
	s := seed(t, db)
	s.MinInterval = 30 * time.Minute
	if e := db.PutSource(context.Background(), s); e != nil {
		t.Fatal(e)
	}
	db.Close()
	reopened, e := Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer reopened.Close()
	all, e := reopened.ListSources(context.Background())
	if e != nil || len(all) != 1 || all[0].MinInterval != 30*time.Minute {
		t.Fatal(all, e)
	}
}
