package catalog

import (
	"mi-noticiero/internal/domain"
	"os"
	"testing"
)

func TestCatalogSelectionRoutesRepresentativeArticles(t *testing.T) {
	b, err := os.ReadFile("../../catalog/sources.json")
	if err != nil {
		t.Fatal(err)
	}
	c, err := Parse(b)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name             string
		source, category domain.ID
		article          domain.Article
		want             bool
	}{
		{"foreign politics leave Ecuador", "comercio", "ecuador", domain.Article{Title: "Senado de Paraguay abre juicio", URL: "https://www.elcomercio.com/actualidad/mundo/senado-paraguay/", Topics: []string{"Política", "Mundo"}}, false},
		{"foreign politics enter world", "comercio", "mundo", domain.Article{Title: "Senado de Paraguay abre juicio", URL: "https://www.elcomercio.com/actualidad/mundo/senado-paraguay/"}, true},
		{"Ecuador security stays", "comercio", "ecuador", domain.Article{Title: "Fiscalía de Nueva York investiga a Bucaram", URL: "https://www.elcomercio.com/actualidad/seguridad/fiscalia-bucaram/"}, true},
		{"local football moves to sports", "comercio", "deportes", domain.Article{Title: "Barcelona SC registra presidente", URL: "https://www.elcomercio.com/deportes/futbol/barcelona/"}, true},
		{"console sales leave anime", "ann", "anime-manga", domain.Article{Title: "PlayStation 5 Reaches 97 Million Shipments", Topics: []string{"Games"}}, false},
		{"manga coverage stays", "ann", "anime-manga", domain.Article{Title: "Interview with The Vermilion Mask writer", Topics: []string{"Manga"}}, true},
		{"manga live action stays", "ann", "anime-manga", domain.Article{Title: "Live-Action Wandance Film Trailer", Topics: []string{"Live-Action"}}, true},
		{"model launch stays", "openai", "ia", domain.Article{Title: "A new frontier model", Topics: []string{"Product"}}, true},
		{"customer story leaves", "openai", "ia", domain.Article{Title: "Cult.fit builds operational muscle with Codex", URL: "https://openai.com/index/cultfit-builds-with-codex"}, false},
		{"corporate announcement leaves", "openai", "ia", domain.Article{Title: "New company acquisition", Topics: []string{"Company"}}, false},
		{"autonomous engineering stays", "openai", "ia", domain.Article{Title: "A thousand fewer paths to root", Excerpt: "An autonomous pipeline for vulnerabilities", Topics: []string{"Security"}}, true},
		{"agent tools stay", "huggingface", "ia", domain.Article{Title: "Transformers integration for language models"}, true},
		{"regional macroeconomy leaves AI", "google-ai", "ia", domain.Article{Title: "Southeast Asia digital economy grows", Topics: []string{"AI", "Google in Asia"}}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var found bool
			for _, a := range c.Selection.Assignments {
				if a.SourceID == tc.source && a.CategoryID == tc.category {
					found = true
					if got := domain.MatchArticle(a.Rule, tc.article); got != tc.want {
						t.Fatalf("selection=%v want=%v", got, tc.want)
					}
				}
			}
			if !found {
				t.Fatal("missing category policy")
			}
		})
	}
}
