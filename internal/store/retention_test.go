package store

import (
	"context"
	"mi-noticiero/internal/domain"
	"testing"
	"time"
)

func TestExpiredHistoryStaysOutButSourceDateIsKept(t *testing.T) {
	db, _ := testDB(t)
	s := seed(t, db)
	ctx := context.Background()
	now := time.Now().UTC()
	old := now.Add(-50 * 24 * time.Hour)
	r := domain.FetchResult{CheckedAt: now, Entries: []domain.Entry{{ExternalID: "old", Article: domain.Article{Title: "Quiet game update", URL: "https://example.com/old", ModifiedAt: &old, DatePrecision: "day"}}}}
	if e := db.Ingest(ctx, s, r); e != nil {
		t.Fatal(e)
	}
	p, e := db.ListArticles(ctx, domain.ListQuery{})
	if e != nil || len(p.Items) != 0 {
		t.Fatalf("old history reintroduced: %+v %v", p, e)
	}
	statuses, _ := db.GetStatuses(ctx)
	if len(statuses) != 1 || statuses[0].LatestUpdatedAt == nil || !statuses[0].LatestUpdatedAt.Equal(old) {
		t.Fatal(statuses)
	}
}
func TestPrunedHistoryDoesNotReappearOnNextFetch(t *testing.T) {
	db, _ := testDB(t)
	s := seed(t, db)
	ctx := context.Background()
	old := time.Now().Add(-40 * 24 * time.Hour)
	ingest(t, db, s, "Old story", "", old)
	if _, e := db.Prune(ctx, time.Now()); e != nil {
		t.Fatal(e)
	}
	if e := db.Ingest(ctx, s, domain.FetchResult{CheckedAt: time.Now(), Entries: []domain.Entry{{ExternalID: "guid-1", Article: domain.Article{Title: "Old story", URL: "https://example.com/article", PublishedAt: &old}}}}); e != nil {
		t.Fatal(e)
	}
	p, e := db.ListArticles(ctx, domain.ListQuery{})
	if e != nil || len(p.Items) != 0 {
		t.Fatalf("pruned history returned: %+v %v", p, e)
	}
}
func TestSavedExpiredEntryCanStillEnrichWithoutChangingSnapshot(t *testing.T) {
	db, _ := testDB(t)
	s := seed(t, db)
	ctx := context.Background()
	old := time.Now().Add(-40 * 24 * time.Hour)
	id := ingest(t, db, s, "Old title", "", old)
	if e := db.SaveArticle(ctx, id); e != nil {
		t.Fatal(e)
	}
	if e := db.Ingest(ctx, s, domain.FetchResult{CheckedAt: time.Now(), Entries: []domain.Entry{{ExternalID: "guid-1", Article: domain.Article{Title: "Changed", URL: "https://example.com/article", PublishedAt: &old, BodyHTML: "<p>enriched</p>", ContentKind: "body"}}}}); e != nil {
		t.Fatal(e)
	}
	snap, e := db.GetSavedArticle(ctx, id)
	if e != nil || snap.Article.Title != "Old title" || snap.Article.BodyHTML != "<p>enriched</p>" {
		t.Fatalf("%+v %v", snap, e)
	}
}
