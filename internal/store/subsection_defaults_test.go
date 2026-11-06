package store

import (
	"context"
	"mi-noticiero/internal/domain"
	"testing"
	"time"
)

func subsectionDefaults() domain.SubsectionDefaults {
	return domain.SubsectionDefaults{Version: "sections-test", ParentNames: map[domain.ID]string{"sports": "Deportes"}, Links: []domain.Category{{ID: "mmos", ParentID: "games"}}, Categories: []domain.Category{{ID: "chelsea", Name: "Chelsea FC", ParentID: "sports"}}, Sources: []domain.Source{{ID: "club", PublisherID: "guardian", Name: "Club feed", URL: "https://example.com/chelsea/rss", Kind: "feed", Enabled: true}}, Assignments: []domain.Assignment{{SourceID: "club", CategoryID: "chelsea", Rule: domain.Rule{Terms: []string{"chelsea"}}}}}
}
func TestSubsectionDefaultsMapRolesAndPreserveImportedSourcesAndRules(t *testing.T) {
	db, _ := testDB(t)
	ctx := context.Background()
	if e := db.InstallFeature(ctx, featureFixture()); e != nil {
		t.Fatal(e)
	}
	roles, _ := db.FeatureCategories(ctx)
	db.PutCategory(ctx, domain.Category{ID: "custom-sports", Name: "Deportes", Rank: 3})
	db.PutCategory(ctx, domain.Category{ID: "custom-club", Name: "Chelsea FC", Rank: 8})
	db.PutSource(ctx, domain.Source{ID: "import", Name: "My club feed", PublisherID: "mine", URL: "https://example.com/chelsea/rss", Kind: "feed", Enabled: false})
	db.SetAssignment(ctx, domain.Assignment{SourceID: "import", CategoryID: "custom-club", Rule: domain.Rule{Terms: []string{"personal"}}})
	if e := db.InstallSubsections(ctx, subsectionDefaults()); e != nil {
		t.Fatal(e)
	}
	cats, _ := db.ListCategories(ctx)
	for _, c := range cats {
		if c.ID == roles["mmos"] && c.ParentID != roles["games"] {
			t.Fatal("MMO ID not reparented", c)
		}
		if c.ID == "custom-club" && c.ParentID != "custom-sports" {
			t.Fatal("custom category not reused", c)
		}
	}
	sources, _ := db.ListSources(ctx)
	if len(sources) != 2 {
		t.Fatal("source duplicated", sources)
	}
	for _, s := range sources {
		if s.ID == "import" && (s.Enabled || s.Name != "My club feed") {
			t.Fatal("source preferences reset", s)
		}
	}
	assignments, _ := db.ListAssignments(ctx)
	for _, a := range assignments {
		if a.CategoryID == "custom-club" && (a.SourceID != "import" || a.Rule.Terms[0] != "personal") {
			t.Fatal("custom rule reset", a)
		}
	}
	if e := db.DeleteCategory(ctx, "custom-club"); e != nil {
		t.Fatal(e)
	}
	m := domain.Category{}
	for _, c := range cats {
		if c.ID == roles["mmos"] {
			m = c
		}
	}
	m.ParentID = ""
	db.PutCategory(ctx, m)
	if e := db.InstallSubsections(ctx, subsectionDefaults()); e != nil {
		t.Fatal(e)
	}
	cats, _ = db.ListCategories(ctx)
	for _, c := range cats {
		if c.ID == "custom-club" || c.ID == roles["mmos"] && c.ParentID != "" {
			t.Fatal("startup restored customization", cats)
		}
	}
}
func TestSubsectionDefaultsSkipMissingParentAndRollbackInvalidSource(t *testing.T) {
	ctx := context.Background()
	db, _ := testDB(t)
	b := subsectionDefaults()
	if e := db.InstallSubsections(ctx, b); e != nil {
		t.Fatal(e)
	}
	cats, _ := db.ListCategories(ctx)
	sources, _ := db.ListSources(ctx)
	if len(cats) != 0 || len(sources) != 0 {
		t.Fatal("deleted parent resurrected", cats, sources)
	}
	db2, _ := testDB(t)
	db2.PutCategory(ctx, domain.Category{ID: "sports", Name: "Deportes"})
	b.Sources[0].URL = "javascript:bad"
	if e := db2.InstallSubsections(ctx, b); e == nil {
		t.Fatal("invalid source accepted")
	}
	cats, _ = db2.ListCategories(ctx)
	if len(cats) != 1 {
		t.Fatal("partial install", cats)
	}
	if _, e := db2.Metadata(ctx, "subsections:"+b.Version); e == nil {
		t.Fatal("failed install marked complete")
	}
}
func TestSubsectionDefaultsReclassifyCacheAndKeepSnapshots(t *testing.T) {
	db, _ := testDB(t)
	ctx := context.Background()
	s := seed(t, db)
	db.PutCategory(ctx, domain.Category{ID: "sports", Name: "Deportes", Rank: 3})
	id := ingest(t, db, s, "Chelsea win", "<p>original</p>", time.Now())
	db.SaveArticle(ctx, id)
	b := subsectionDefaults()
	b.Sources = nil
	b.Assignments[0].SourceID = s.ID
	if e := db.InstallSubsections(ctx, b); e != nil {
		t.Fatal(e)
	}
	cats, _ := db.ListCategories(ctx)
	var child domain.ID
	for _, c := range cats {
		if c.Name == "Chelsea FC" {
			child = c.ID
		}
	}
	p, e := db.ListArticles(ctx, domain.ListQuery{CategoryID: child})
	if e != nil || len(p.Items) != 1 {
		t.Fatalf("cache not classified %+v %v", p, e)
	}
	saved, e := db.GetSavedArticle(ctx, id)
	if e != nil || len(saved.CategoryNames) != 1 || saved.CategoryNames[0] != "Ecuador" {
		t.Fatal("snapshot changed", saved, e)
	}
}
