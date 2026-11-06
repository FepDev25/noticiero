package store

import (
	"context"
	"encoding/json"
	"mi-noticiero/internal/domain"
	"os"
	"testing"
	"time"
)

func gamesBundle(t *testing.T) domain.FeatureBundle {
	b, e := os.ReadFile("../../catalog/games.json")
	if e != nil {
		t.Fatal(e)
	}
	var v struct {
		Feature domain.FeatureBundle `json:"feature"`
	}
	if e = json.Unmarshal(b, &v); e != nil {
		t.Fatal(e)
	}
	return v.Feature
}
func ingestGameStory(t *testing.T, db *DB, s domain.Source, title string) {
	t.Helper()
	now := time.Now()
	if e := db.Ingest(context.Background(), s, domain.FetchResult{CheckedAt: now, Entries: []domain.Entry{{ExternalID: title, Article: domain.Article{Title: title, URL: "https://example.com/review", PublishedAt: &now}}}}); e != nil {
		t.Fatal(e)
	}
}
func TestFeaturePreservesExistingCategorySelection(t *testing.T) {
	db, _ := testDB(t)
	ctx := context.Background()
	b := gamesBundle(t)
	var s domain.Source
	for _, v := range b.Sources {
		if v.ID == "games-gw2" {
			s = v
		}
	}
	s.ID = "my-source"
	s.FollowScope = ""
	db.PutSource(ctx, s)
	db.PutCategory(ctx, domain.Category{ID: "my-games", Name: "Juegos"})
	db.SetAssignment(ctx, domain.Assignment{SourceID: s.ID, CategoryID: "my-games", Rule: domain.Rule{Terms: []string{"Afterlife"}}})
	ingestGameStory(t, db, s, "Announcing Guild Wars Afterlife")
	before, _ := db.ListArticles(ctx, domain.ListQuery{CategoryID: "my-games"})
	if e := db.InstallFeature(ctx, b); e != nil {
		t.Fatal(e)
	}
	after, e := db.ListArticles(ctx, domain.ListQuery{CategoryID: "my-games"})
	if len(before.Items) != 1 || e != nil || len(after.Items) != 1 {
		t.Fatalf("before=%d after=%d err=%v", len(before.Items), len(after.Items), e)
	}
}
func TestFollowEditorCanBroadenDefaultSelection(t *testing.T) {
	db, _ := testDB(t)
	ctx := context.Background()
	b := gamesBundle(t)
	if e := db.InstallFeature(ctx, b); e != nil {
		t.Fatal(e)
	}
	var s domain.Source
	for _, v := range b.Sources {
		if v.ID == "games-ff" {
			s = v
		}
	}
	ingestGameStory(t, db, s, "FINAL FANTASY Sale News!")
	fs, _ := db.ListFollows(ctx)
	for _, f := range fs {
		if f.ID == "final-fantasy" {
			for i := range f.Matchers {
				if f.Matchers[i].SourceID == s.ID {
					f.Matchers[i].Rule = domain.Rule{}
				}
			}
			if e := db.PutFollow(ctx, f); e != nil {
				t.Fatal(e)
			}
		}
	}
	roles, _ := db.FeatureCategories(ctx)
	p, e := db.ListArticles(ctx, domain.ListQuery{CategoryID: roles["games"], FollowID: "final-fantasy"})
	if e != nil || len(p.Items) != 1 {
		t.Fatalf("after clearing FF exclusion, count=%d err=%v", len(p.Items), e)
	}
}
func TestDiscoveryRejectsOtherGenresAndIOS(t *testing.T) {
	b := gamesBundle(t)
	for _, x := range []struct{ source, title string }{{"mmos-mobile", "Co-op RPG launches on Android"}, {"mmos-new", "New MMORPG announced as iOS exclusive"}, {"mmos-beta", "New MMORPG announced as iOS exclusive"}} {
		for _, a := range b.Assignments {
			if string(a.SourceID) == x.source && domain.MatchArticle(a.Rule, domain.Article{Title: x.title}) {
				t.Errorf("%s accepts %q", x.source, x.title)
			}
		}
	}
}
func TestFollowEditorKeepsIndependentCategoryRule(t *testing.T) {
	db, _ := testDB(t)
	ctx := context.Background()
	b := gamesBundle(t)
	if e := db.InstallFeature(ctx, b); e != nil {
		t.Fatal(e)
	}
	roles, _ := db.FeatureCategories(ctx)
	var s domain.Source
	for _, v := range b.Sources {
		if v.ID == "games-ff" {
			s = v
		}
	}
	ingestGameStory(t, db, s, "FINAL FANTASY Sale News!")
	if e := db.SetAssignment(ctx, domain.Assignment{SourceID: s.ID, CategoryID: roles["games"], Rule: domain.Rule{Terms: []string{"resonance"}}}); e != nil {
		t.Fatal(e)
	}
	fs, _ := db.ListFollows(ctx)
	for _, f := range fs {
		if f.ID == "final-fantasy" {
			for i := range f.Matchers {
				if f.Matchers[i].SourceID == s.ID {
					f.Matchers[i].Rule = domain.Rule{}
				}
			}
			if e := db.PutFollow(ctx, f); e != nil {
				t.Fatal(e)
			}
		}
	}
	p, e := db.ListArticles(ctx, domain.ListQuery{CategoryID: roles["games"], FollowID: "final-fantasy"})
	if e != nil || len(p.Items) != 0 {
		t.Fatalf("custom category rule bypassed: %+v %v", p, e)
	}
}
func TestFollowAndDiscoveryRulesHaveIndependentEffects(t *testing.T) {
	db, _ := testDB(t)
	ctx := context.Background()
	b := featureFixture()
	b.Categories = []domain.Category{{ID: "mmos", Name: "MMOs"}}
	b.Sources[0].FollowScope = "mmos"
	b.Sources[0].Discovery = true
	b.Assignments[0].CategoryID = "mmos"
	b.Assignments[0].Rule = domain.Rule{Terms: []string{"mmorpg"}}
	b.Follows[0].Scope = "mmos"
	b.Follows[0].Matchers[0].Rule = domain.Rule{Terms: []string{"guild wars 3"}}
	if e := db.InstallFeature(ctx, b); e != nil {
		t.Fatal(e)
	}
	ingestGameStory(t, db, b.Sources[0], "Guild Wars 3 announcement")
	roles, _ := db.FeatureCategories(ctx)
	for view, want := range map[string]int{"followed": 1, "discover": 0} {
		p, e := db.ListArticles(ctx, domain.ListQuery{CategoryID: roles["mmos"], MMOView: view})
		if e != nil || len(p.Items) != want {
			t.Fatalf("%s: %+v %v", view, p, e)
		}
	}
}

func TestEditingCategoryRulePreservesFollowRouting(t *testing.T) {
	db, _ := testDB(t)
	ctx := context.Background()
	b := featureFixture()
	if e := db.InstallFeature(ctx, b); e != nil {
		t.Fatal(e)
	}
	s := b.Sources[0]
	ingestGameStory(t, db, s, "Game announcement")
	roles, _ := db.FeatureCategories(ctx)
	if e := db.SetAssignment(ctx, domain.Assignment{SourceID: s.ID, CategoryID: roles["games"], Rule: domain.Rule{}}); e != nil {
		t.Fatal(e)
	}
	f := b.Follows[0]
	f.Enabled = false
	if e := db.PutFollow(ctx, f); e != nil {
		t.Fatal(e)
	}
	p, e := db.ListArticles(ctx, domain.ListQuery{CategoryID: roles["games"]})
	if e != nil || len(p.Items) != 0 {
		t.Fatalf("editing category lost follow routing: %+v %v", p, e)
	}
}
