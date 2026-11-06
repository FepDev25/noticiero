package store

import (
	"context"
	"mi-noticiero/internal/domain"
	"path/filepath"
	"testing"
	"time"
)

func TestFollowsFilterBeforePaginationAndPreserveSharedNewsAndSaved(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "news.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	s := seed(t, db)
	s.FollowScope = "games"
	if err = db.PutSource(ctx, s); err != nil {
		t.Fatal(err)
	}
	if err = db.sql.Exec("INSERT INTO feature_categories(role,category_id) VALUES('games','ecuador')"); err != nil {
		t.Fatal(err)
	}
	if err = db.sql.Exec("INSERT INTO follow_assignments(source_id,category_id) VALUES(?,?)", s.ID, "ecuador"); err != nil {
		t.Fatal(err)
	}
	a := domain.Follow{ID: "gw2", Name: "Guild Wars 2", Scope: "games", Enabled: true, Matchers: []domain.FollowMatcher{{SourceID: s.ID, Rule: domain.Rule{Terms: []string{"guild wars 2"}}}}}
	b := domain.Follow{ID: "wild", Name: "Wild Rift", Scope: "games", Enabled: true, Matchers: []domain.FollowMatcher{{SourceID: s.ID, Rule: domain.Rule{Terms: []string{"wild rift"}}}}}
	for _, f := range []domain.Follow{a, b} {
		if err = db.PutFollow(ctx, f); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Now().UTC()
	entries := []domain.Entry{}
	for i, title := range []string{"Guild Wars 2 expansion", "Wild Rift balance", "Guild Wars 2 and Wild Rift news", "Unrelated game"} {
		entries = append(entries, domain.Entry{ExternalID: title, Article: domain.Article{Title: title, URL: "https://example.com/" + string(rune('a'+i)), FirstSeenAt: now.Add(time.Duration(i) * time.Second)}})
	}
	if err = db.Ingest(ctx, s, domain.FetchResult{Entries: entries, CheckedAt: now}); err != nil {
		t.Fatal(err)
	}
	p, err := db.ListArticles(ctx, domain.ListQuery{CategoryID: "ecuador", FollowID: "gw2", Limit: 1})
	if err != nil || len(p.Items) != 1 || p.NextCursor == "" {
		t.Fatalf("page %+v %v", p, err)
	}
	cursor := p.NextCursor
	p2, err := db.ListArticles(ctx, domain.ListQuery{CategoryID: "ecuador", FollowID: "gw2", Limit: 1, Cursor: cursor})
	if err != nil || len(p2.Items) != 1 || p.Items[0].ID == p2.Items[0].ID {
		t.Fatalf("paging %+v %v", p2, err)
	}
	if _, err = db.ListArticles(ctx, domain.ListQuery{CategoryID: "ecuador", FollowID: "wild", Cursor: cursor}); err == nil {
		t.Fatal("cross-follow cursor accepted")
	}
	var savedID domain.ID
	for _, r := range append(p.Items, p2.Items...) {
		if r.Title == "Guild Wars 2 expansion" {
			savedID = r.ID
		}
	}
	if savedID == "" {
		t.Fatal("missing fixture")
	}
	if err = db.SaveArticle(ctx, savedID); err != nil {
		t.Fatal(err)
	}
	a.Enabled = false
	if err = db.PutFollow(ctx, a); err != nil {
		t.Fatal(err)
	}
	all, err := db.ListArticles(ctx, domain.ListQuery{CategoryID: "ecuador"})
	if err != nil || len(all.Items) != 2 {
		t.Fatalf("shared game lost or disabled game retained: %+v %v", all, err)
	}
	if _, err = db.GetSavedArticle(ctx, savedID); err != nil {
		t.Fatal(err)
	}

}
func TestMMOViewsAndUpdatedOnlyOrdering(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "news.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	s := seed(t, db)
	s.FollowScope = "mmos"
	s.Discovery = true
	if err = db.PutSource(ctx, s); err != nil {
		t.Fatal(err)
	}
	if err = db.sql.Exec("INSERT INTO feature_categories(role,category_id) VALUES('mmos','ecuador')"); err != nil {
		t.Fatal(err)
	}
	if err = db.PutFollow(ctx, domain.Follow{ID: "gw3", Name: "Guild Wars 3", Scope: "mmos", Enabled: true, Matchers: []domain.FollowMatcher{{SourceID: s.ID, Rule: domain.Rule{Terms: []string{"guild wars 3"}}}}}); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	old := now.Add(-24 * time.Hour)
	older := now.Add(-48 * time.Hour)
	r := domain.FetchResult{CheckedAt: now, Entries: []domain.Entry{{ExternalID: "one", Article: domain.Article{Title: "Guild Wars 3 beta", URL: "https://example.com/gw3", ModifiedAt: &old, FirstSeenAt: now}}, {ExternalID: "two", Article: domain.Article{Title: "New MMO announced", URL: "https://example.com/new", ModifiedAt: &older, FirstSeenAt: now}}}}
	if err = db.Ingest(ctx, s, r); err != nil {
		t.Fatal(err)
	}
	for view, count := range map[string]int{"": 2, "discover": 2, "followed": 1} {
		p, err := db.ListArticles(ctx, domain.ListQuery{CategoryID: "ecuador", MMOView: view})
		if err != nil || len(p.Items) != count {
			t.Fatalf("%s %+v %v", view, p, err)
		}
		if p.Items[0].ModifiedAt == nil || p.Items[0].PublishedAt != nil || p.Items[0].Title != "Guild Wars 3 beta" {
			t.Fatalf("update time/order lost: %+v", p.Items)
		}
	}
}

func TestSavedListKeepsFollowNamesAfterFollowDeletion(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "news.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	s := seed(t, db)
	f := domain.Follow{ID: "f", Name: "Mi juego", Scope: "games", Enabled: true, Matchers: []domain.FollowMatcher{{SourceID: s.ID}}}
	if err = db.PutFollow(ctx, f); err != nil {
		t.Fatal(err)
	}
	id := ingest(t, db, s, "Noticia", "<p>Cuerpo original</p>", time.Now())
	if err = db.SaveArticle(ctx, id); err != nil {
		t.Fatal(err)
	}
	if err = db.DeleteFollow(ctx, f.ID); err != nil {
		t.Fatal(err)
	}
	page, err := db.ListArticles(ctx, domain.ListQuery{SavedOnly: true})
	if err != nil || len(page.Items) != 1 || len(page.Items[0].FollowNames) != 1 || page.Items[0].FollowNames[0] != "Mi juego" {
		t.Fatalf("saved follow attribution lost: %+v %v", page, err)
	}
}
