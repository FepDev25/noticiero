package store

import (
	"context"
	"encoding/json"
	"mi-noticiero/internal/domain"
	"testing"
	"time"
)

func nestedCategory(t *testing.T, id, name string, rank int, parent string) domain.Category {
	t.Helper()
	raw, _ := json.Marshal(map[string]any{"id": id, "name": name, "rank": rank, "parentId": parent})
	var c domain.Category
	if e := json.Unmarshal(raw, &c); e != nil {
		t.Fatal(e)
	}
	return c
}
func parentOf(t *testing.T, c domain.Category) string {
	t.Helper()
	raw, _ := json.Marshal(c)
	var v map[string]any
	json.Unmarshal(raw, &v)
	p, _ := v["parentId"].(string)
	return p
}
func TestCategoryHierarchyPersistsAndPromotesChildren(t *testing.T) {
	db, path := testDB(t)
	ctx := context.Background()
	for _, c := range []domain.Category{nestedCategory(t, "games", "Juegos", 5, ""), nestedCategory(t, "mmos", "MMOs", 6, "games")} {
		if e := db.PutCategory(ctx, c); e != nil {
			t.Fatal(e)
		}
	}
	other, e := Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer other.Close()
	cats, e := other.ListCategories(ctx)
	if e != nil || parentOf(t, cats[1]) != "games" {
		t.Fatalf("hierarchy not persisted %+v %v", cats, e)
	}
	c := cats[1]
	c.Name = "Mis MMOs"
	if e = db.PutCategory(ctx, c); e != nil {
		t.Fatal(e)
	}
	if e = db.DeleteCategory(ctx, "games"); e != nil {
		t.Fatal(e)
	}
	cats, e = db.ListCategories(ctx)
	if e != nil || len(cats) != 1 || cats[0].Name != "Mis MMOs" || parentOf(t, cats[0]) != "" {
		t.Fatalf("child not promoted %+v %v", cats, e)
	}
}
func TestCategoryHierarchyRejectsMissingSelfAndNestedParents(t *testing.T) {
	db, _ := testDB(t)
	ctx := context.Background()
	db.PutCategory(ctx, nestedCategory(t, "root", "Root", 0, ""))
	db.PutCategory(ctx, nestedCategory(t, "child", "Child", 1, "root"))
	for _, c := range []domain.Category{nestedCategory(t, "bad", "Bad", 2, "missing"), nestedCategory(t, "self", "Self", 2, "self"), nestedCategory(t, "nested", "Nested", 2, "child"), nestedCategory(t, "root", "Root", 0, "child")} {
		if e := db.PutCategory(ctx, c); e == nil {
			t.Errorf("accepted invalid hierarchy: %+v", c)
		}
	}
	cats, _ := db.ListCategories(ctx)
	if len(cats) != 2 {
		t.Fatal("partial category inserts", cats)
	}
}
func TestSubsectionUsesRootPriorityAndItsOwnPaginatedList(t *testing.T) {
	db, _ := testDB(t)
	ctx := context.Background()
	for _, c := range []domain.Category{nestedCategory(t, "sports", "Deportes", 3, ""), nestedCategory(t, "games", "Juegos", 5, ""), nestedCategory(t, "chelsea", "Chelsea FC", 8, "sports")} {
		if e := db.PutCategory(ctx, c); e != nil {
			t.Fatal(e)
		}
	}
	now := time.Now()
	for i, cat := range []domain.ID{"chelsea", "games"} {
		s := domain.Source{ID: cat, PublisherID: cat, Name: string(cat), URL: "https://example.com/" + string(cat), Kind: "feed", Enabled: true}
		db.PutSource(ctx, s)
		db.SetAssignment(ctx, domain.Assignment{SourceID: s.ID, CategoryID: cat})
		if e := db.Ingest(ctx, s, domain.FetchResult{CheckedAt: now, Entries: []domain.Entry{{Article: domain.Article{Title: string(cat), URL: s.URL + "/article", FirstSeenAt: now.Add(time.Duration(i) * time.Hour)}}}}); e != nil {
			t.Fatal(e)
		}
	}
	p, e := db.ListArticles(ctx, domain.ListQuery{Limit: 1})
	if e != nil || len(p.Items) != 1 || p.Items[0].Title != "chelsea" {
		t.Fatalf("lost root priority %+v %v", p, e)
	}
	p, e = db.ListArticles(ctx, domain.ListQuery{CategoryID: "sports"})
	if e != nil || len(p.Items) != 0 {
		t.Fatalf("parent unexpectedly aggregates child %+v %v", p, e)
	}
	p, e = db.ListArticles(ctx, domain.ListQuery{CategoryID: "chelsea", Limit: 1})
	if e != nil || len(p.Items) != 1 || p.Items[0].Title != "chelsea" {
		t.Fatalf("child filter %+v %v", p, e)
	}
}
