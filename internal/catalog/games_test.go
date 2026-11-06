package catalog

import (
	"mi-noticiero/internal/domain"
	"os"
	"testing"
)

func TestGamesCatalogCoversRequestedProfilesWithoutEmulation(t *testing.T) {
	raw, err := os.ReadFile("../../catalog/games.json")
	if err != nil {
		t.Fatal(err)
	}
	var c Catalog
	if err = AddFeature(&c, raw); err != nil {
		t.Fatal(err)
	}
	if len(c.Feature.Follows) != 12 {
		t.Fatalf("expected eleven games plus GW3, got %d", len(c.Feature.Follows))
	}
	sources := map[domain.ID]domain.Source{}
	recipes := map[string]bool{}
	for _, r := range c.Recipes {
		recipes[r.ID] = true
	}
	for _, s := range c.Feature.Sources {
		sources[s.ID] = s
		if s.Kind == "site" && !recipes[s.RecipeID] {
			t.Fatalf("missing recipe %s", s.ID)
		}
	}
	games, mmos := 0, 0
	for _, f := range c.Feature.Follows {
		if err = domain.ValidateFollow(f); err != nil {
			t.Fatal(f.Name, err)
		}
		if !f.Enabled {
			t.Fatal("initial requested follow disabled")
		}
		if f.Scope == "games" {
			games++
		} else {
			mmos++
		}
		usable := false
		for _, m := range f.Matchers {
			s, exists := sources[m.SourceID]
			if !exists {
				t.Fatalf("missing source %s", m.SourceID)
			}
			usable = usable || s.Enabled && s.Verified
		}
		if !usable {
			t.Fatalf("no checked coverage for %s", f.Name)
		}
	}
	if games != 11 || mmos != 1 {
		t.Fatalf("games=%d mmos=%d", games, mmos)
	}
	for _, s := range c.Feature.Sources {
		if domain.Match(domain.Rule{Terms: []string{"emulation", "romhack", "recompilation", "dolphin"}}, s.Name, s.URL) {
			t.Fatalf("excluded niche added: %s", s.Name)
		}
	}
}
func TestGamesCatalogSeparatesRiotAndMarksAndroidCoverage(t *testing.T) {
	raw, _ := os.ReadFile("../../catalog/games.json")
	var c Catalog
	if err := AddFeature(&c, raw); err != nil {
		t.Fatal(err)
	}
	var lol, wild, dls domain.Follow
	for _, f := range c.Feature.Follows {
		switch f.ID {
		case "league-of-legends":
			lol = f
		case "wild-rift":
			wild = f
		case "dream-league-soccer":
			dls = f
		}
	}
	if len(lol.Matchers) == 0 || len(wild.Matchers) == 0 || dls.Coverage == "" {
		t.Fatal("profiles incomplete")
	}
	for _, m := range lol.Matchers {
		if m.SourceID == "games-wild" {
			t.Fatal("Wild Rift source attached to PC LoL")
		}
		if m.SourceID == "games-shared" && domain.MatchArticle(m.Rule, domain.Article{Title: "League of Legends: Wild Rift balance"}) {
			t.Fatal("shared news misclassifies Wild Rift as LoL PC")
		}
	}
	if len(dls.Platforms) != 1 || dls.Platforms[0] != "Android" {
		t.Fatal("wrong mobile platform")
	}
}

func TestGamesCatalogKeepsNewsAndRejectsRoutineNoise(t *testing.T) {
	raw, _ := os.ReadFile("../../catalog/games.json")
	var c Catalog
	AddFeature(&c, raw)
	cases := []struct {
		follow, source, title string
		topics                []string
		want                  bool
	}{
		{"final-fantasy", "games-ff", "FINAL FANTASY Sale News!", nil, false},
		{"final-fantasy", "games-ff14", "The Lodestone Maintenance", []string{"Maintenance"}, false},
		{"final-fantasy", "games-ff14", "Patch 8.1 notes", []string{"Updates"}, true},
		{"cuphead", "games-cuphead", "Celebrate Mighty Cuphead Adventure with Magnificent Merch!", nil, false},
		{"clash-royale", "games-clash", "New season balance changes", nil, true},
		{"guild-wars-2", "games-gw2", "Announcing Guild Wars Afterlife", nil, false},
		{"elder-scrolls", "games-eso", "The Stream Team: an Elder Scrolls Online journey", nil, false},
	}
	for _, tt := range cases {
		got := false
		for _, f := range c.Feature.Follows {
			if string(f.ID) == tt.follow {
				for _, m := range f.Matchers {
					if string(m.SourceID) == tt.source {
						got = domain.MatchArticle(m.Rule, domain.Article{Title: tt.title, Topics: tt.topics})
					}
				}
			}
		}
		if got != tt.want {
			t.Errorf("%s: got %v want %v", tt.title, got, tt.want)
		}
	}
}
