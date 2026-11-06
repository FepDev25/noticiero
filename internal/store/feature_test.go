package store

import (
	"context"
	"mi-noticiero/internal/domain"
	"path/filepath"
	"testing"
)

func featureFixture() domain.FeatureBundle {
	return domain.FeatureBundle{Version: "games-test-v1", Categories: []domain.Category{{ID: "games", Name: "Juegos"}, {ID: "mmos", Name: "MMOs"}}, Sources: []domain.Source{{ID: "game-source", PublisherID: "publisher", Name: "Oficial", URL: "https://games.example/feed", Kind: "feed", Enabled: true, FollowScope: "games"}}, Assignments: []domain.Assignment{{SourceID: "game-source", CategoryID: "games"}}, Follows: []domain.Follow{{ID: "game", Name: "Mi juego", Scope: "games", Enabled: true, Matchers: []domain.FollowMatcher{{SourceID: "game-source"}}}}}
}
func TestFeatureInstallReusesIdentitiesAndRespectsUserChoices(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "n.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	if err = db.PutCategory(ctx, domain.Category{ID: "user-games", Name: "Juegos", Rank: 9}); err != nil {
		t.Fatal(err)
	}
	if err = db.PutSource(ctx, domain.Source{ID: "user-feed", PublisherID: "mine", Name: "Mi fuente", URL: "https://games.example/feed?utm_source=old", Kind: "feed", Enabled: false}); err != nil {
		t.Fatal(err)
	}
	if err = db.SetAssignment(ctx, domain.Assignment{SourceID: "user-feed", CategoryID: "user-games", Rule: domain.Rule{Terms: []string{"personal"}}}); err != nil {
		t.Fatal(err)
	}
	bundle := featureFixture()
	if err = db.InstallFeature(ctx, bundle); err != nil {
		t.Fatal(err)
	}
	cats, err := db.ListCategories(ctx)
	if err != nil || len(cats) != 2 {
		t.Fatalf("duplicate category %+v %v", cats, err)
	}
	roles, err := db.FeatureCategories(ctx)
	if err != nil || roles["games"] != "user-games" {
		t.Fatalf("category mapping %+v %v", roles, err)
	}
	src, err := db.ListSources(ctx)
	if err != nil || len(src) != 1 || src[0].ID != "user-feed" || src[0].Enabled || src[0].Name != "Mi fuente" {
		t.Fatalf("source customization overwritten %+v %v", src, err)
	}
	follows, err := db.ListFollows(ctx)
	if err != nil || len(follows) != 1 || follows[0].Matchers[0].SourceID != "user-feed" {
		t.Fatalf("matcher identity lost %+v %v", follows, err)
	}
	rules, _ := db.ListAssignments(ctx)
	if len(rules) != 1 || rules[0].Rule.Terms[0] != "personal" {
		t.Fatalf("rule overwritten %+v", rules)
	}
	if err = db.DeleteFollow(ctx, "game"); err != nil {
		t.Fatal(err)
	}
	if err = db.DeleteCategory(ctx, roles["mmos"]); err != nil {
		t.Fatal(err)
	}
	if err = db.InstallFeature(ctx, bundle); err != nil {
		t.Fatal(err)
	}
	follows, _ = db.ListFollows(ctx)
	cats, _ = db.ListCategories(ctx)
	if len(follows) != 0 || len(cats) != 1 {
		t.Fatal("startup restored deleted user data")
	}
}
func TestFeatureInstallRollsBackOnInvalidSource(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "n.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	b := featureFixture()
	b.Sources[0].URL = "javascript:bad"
	if err = db.InstallFeature(ctx, b); err == nil {
		t.Fatal("invalid source accepted")
	}
	cats, _ := db.ListCategories(ctx)
	if len(cats) != 0 {
		t.Fatal("partial installation")
	}
	if _, err = db.Metadata(ctx, "feature:games-test-v1"); err == nil {
		t.Fatal("failed install marked complete")
	}
}
