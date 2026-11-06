package app

import (
	"context"
	"mi-noticiero/internal/catalog"
	"mi-noticiero/internal/domain"
	"mi-noticiero/internal/platform"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestGamesCatalogUpgradeSaveAndOfflineRestart(t *testing.T) {
	raw, e := os.ReadFile("../../catalog/sources.json")
	if e != nil {
		t.Fatal(e)
	}
	c, e := catalog.Parse(raw)
	if e != nil {
		t.Fatal(e)
	}
	sections := c.Subsections
	c.Subsections = domain.SubsectionDefaults{}
	dir := t.TempDir()
	paths := platform.AppPaths{DataDir: filepath.Join(dir, "data"), ConfigDir: filepath.Join(dir, "config"), StateDir: filepath.Join(dir, "state")}
	s, e := New(paths, c, nil)
	if e != nil {
		t.Fatal(e)
	}
	ctx := context.Background()
	if e = s.SetSourceEnabled("bbc-mundo", false); e != nil {
		t.Fatal(e)
	}
	before, e := s.Bootstrap()
	if e != nil {
		t.Fatal(e)
	}
	s.Close()
	c.Subsections = sections
	extra, _ := os.ReadFile("../../catalog/games.json")
	if e = catalog.AddFeature(&c, extra); e != nil {
		t.Fatal(e)
	}
	s, e = New(paths, c, nil)
	if e != nil {
		t.Fatal(e)
	}
	b, e := s.Bootstrap()
	if e != nil || len(b.Categories) != 10 || len(b.Follows) != 12 || len(b.Sources) != 42 {
		t.Fatalf("cats=%d follows=%d sources=%d err=%v", len(b.Categories), len(b.Follows), len(b.Sources), e)
	}
	sportsChildren := 0
	for _, cat := range b.Categories {
		if cat.ID == b.FeatureCategories["mmos"] && cat.ParentID != b.FeatureCategories["games"] {
			t.Fatal("MMOs not nested below Games")
		}
		if cat.ParentID == "deportes" {
			sportsChildren++
		}
	}
	if sportsChildren != 3 {
		t.Fatal("sports subsections missing", sportsChildren)
	}
	for i, cat := range before.Categories {
		if b.Categories[i] != cat {
			t.Fatal("previous category order changed")
		}
	}
	for _, src := range b.Sources {
		if src.ID == "bbc-mundo" && src.Enabled {
			t.Fatal("source reenabled")
		}
	}
	var source domain.Source
	for _, src := range b.Sources {
		if src.ID == "games-lol" {
			source = src
		}
	}
	now := time.Now()
	if e = s.DB.Ingest(ctx, source, domain.FetchResult{CheckedAt: now, Entries: []domain.Entry{{ExternalID: "patch", Article: domain.Article{Title: "League of Legends patch notes", URL: "https://www.leagueoflegends.com/en-us/news/game-updates/test-patch", PublishedAt: &now, BodyHTML: "<p>Original balance notes</p>", ContentKind: "body"}}}}); e != nil {
		t.Fatal(e)
	}
	p, e := s.ListArticles(domain.ListQuery{CategoryID: b.FeatureCategories["games"], FollowID: "league-of-legends"})
	if e != nil || len(p.Items) != 1 {
		t.Fatalf("%+v %v", p, e)
	}
	id := p.Items[0].ID
	if e = s.SaveArticle(id); e != nil {
		t.Fatal(e)
	}
	if e = s.SetFollowEnabled("league-of-legends", false); e != nil {
		t.Fatal(e)
	}
	s.Close()
	s, e = New(paths, c, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	p, e = s.ListArticles(domain.ListQuery{CategoryID: b.FeatureCategories["games"]})
	if e != nil || len(p.Items) != 0 {
		t.Fatalf("disabled game returned %+v %v", p, e)
	}
	v, e := s.GetArticle(id, true)
	if e != nil || v.Article.BodyHTML != "<p>Original balance notes</p>" {
		t.Fatalf("saved offline %+v %v", v, e)
	}
	b, e = s.Bootstrap()
	if e != nil || len(b.Follows) != 12 {
		t.Fatal(e)
	}
	for _, f := range b.Follows {
		if f.ID == "league-of-legends" && f.Enabled {
			t.Fatal("follow reenabled on restart")
		}
	}
}
