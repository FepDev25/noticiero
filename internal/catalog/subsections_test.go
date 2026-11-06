package catalog

import (
	"mi-noticiero/internal/domain"
	"os"
	"testing"
)

func TestSportsSubsectionsSelectTheirOwnEntities(t *testing.T) {
	raw, _ := os.ReadFile("../../catalog/sources.json")
	c, e := Parse(raw)
	if e != nil {
		t.Fatal(e)
	}
	if len(c.Subsections.Categories) != 3 || len(c.Subsections.Links) != 1 {
		t.Fatal("missing subsection defaults")
	}
	cases := []struct {
		source, category, title string
		want                    bool
	}{{"bbc-football", "chelsea-fc", "Chelsea win their Premier League match", true}, {"bbc-football", "chelsea-fc", "Arsenal win", false}, {"guardian-nba", "denver-nuggets", "Jokić leads Nuggets to victory", true}, {"guardian-nba", "denver-nuggets", "Denver Nuggets new season", true}, {"guardian-nba", "denver-nuggets", "Lakers win", false}, {"bbc-tennis", "novak-djokovic", "Djokovic reaches the final", true}, {"bbc-tennis", "novak-djokovic", "Sinner reaches the final", false}}
	for _, tt := range cases {
		found, got := false, false
		for _, a := range c.Subsections.Assignments {
			if string(a.SourceID) == tt.source && string(a.CategoryID) == tt.category {
				found = true
				got = domain.MatchArticle(a.Rule, domain.Article{Title: tt.title})
			}
		}
		if !found || got != tt.want {
			t.Errorf("%s: found=%v match=%v expected=%v", tt.title, found, got, tt.want)
		}
	}
	for _, s := range c.Subsections.Sources {
		if !s.Enabled || !s.Verified {
			t.Fatal("unchecked source enabled", s)
		}
	}
}
