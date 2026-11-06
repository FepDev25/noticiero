package domain

import "testing"

func TestSelectionIncludesAnyPositiveAndExclusionsWin(t *testing.T) {
	rule := Rule{Terms: []string{"anime"}, Topics: []string{"Manga"}, Paths: []string{"/news/"}, ExcludeTerms: []string{"quiz"}, ExcludeTopics: []string{"Games"}, ExcludePaths: []string{"/news/promotions/"}}
	for _, tc := range []struct {
		name    string
		article Article
		want    bool
	}{
		{"title", Article{Title: "New anime season", URL: "https://example.com/a"}, true},
		{"topic", Article{Title: "An interview", Topics: []string{"MANGA"}, URL: "https://example.com/a"}, true},
		{"path", Article{Title: "Trailer", URL: "https://example.com/news/trailer"}, true},
		{"no match", Article{Title: "Console shipments", URL: "https://example.com/a"}, false},
		{"excluded word", Article{Title: "Anime quiz", URL: "https://example.com/a"}, false},
		{"excluded topic", Article{Title: "Anime game", Topics: []string{"Games"}, URL: "https://example.com/a"}, false},
		{"excluded path", Article{Title: "Anime", URL: "https://example.com/news/promotions/offer"}, false},
		{"query is not section", Article{Title: "Console", URL: "https://example.com/a?redirect=/news/"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := MatchArticle(rule, tc.article); got != tc.want {
				t.Fatalf("got %v want %v", got, tc.want)
			}
		})
	}
}
func TestSelectionTopicsAreExactFoldedAndBlankRulesRemainOpen(t *testing.T) {
	if !MatchArticle(Rule{Topics: []string{"politica"}}, Article{Topics: []string{"Política"}}) {
		t.Fatal("accented topic not matched")
	}
	if MatchArticle(Rule{Topics: []string{"AI"}}, Article{Topics: []string{"Thailand"}}) {
		t.Fatal("topic matched substring")
	}
	if !MatchArticle(Rule{Terms: []string{" ", ""}}, Article{Title: "Any article"}) {
		t.Fatal("blank positive values should not hide everything")
	}
	if MatchArticle(Rule{ExcludeTerms: []string{"lottery"}}, Article{Title: "Lottery results"}) {
		t.Fatal("exclusion-only rule ignored")
	}
	if !Match(Rule{Terms: []string{"ecuador"}}, "Economía", "Noticias de Ecuador") {
		t.Fatal("legacy text filter changed")
	}
}
