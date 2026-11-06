package reader

import (
	"context"
	"encoding/json"
	"golang.org/x/net/html"
	"mi-noticiero/internal/catalog"
	"mi-noticiero/internal/domain"
	"mi-noticiero/internal/sources"
	"mi-noticiero/internal/store"
	"net/http"
	"net/url"
	"strings"
)

type View struct {
	ContentHash string         `json:"contentHash"`
	Article     domain.Article `json:"article"`
	SourceName  string         `json:"sourceName"`
	Notice      string         `json:"notice"`
}
type Service struct {
	db      *store.DB
	client  *http.Client
	recipes []catalog.SiteRecipe
}

func New(db *store.DB, c *http.Client, recipes []catalog.SiteRecipe) *Service {
	return &Service{db, c, recipes}
}
func (s *Service) Get(ctx context.Context, id domain.ID) (View, error) {
	a, e := s.db.GetArticle(ctx, id)
	if e != nil {
		return View{}, e
	}
	source, _ := s.db.ArticleSource(ctx, id)
	notice := ""
	if a.BodyHTML == "" && s.client != nil {
		for _, r := range s.recipes {
			if r.ID == source.RecipeID && source.Verified {
				body, e := s.extract(ctx, a.URL, r)
				if e == nil && body != "" {
					a.BodyHTML = body
					a.ContentKind = "body"
					_ = s.db.SetContent(ctx, id, body, "body")
				}
				break
			}
		}
	}
	if a.BodyHTML != "" {
		a.BodyHTML, e = Sanitize(a.BodyHTML, a.URL)
		if e != nil {
			return View{}, e
		}
		notice = "Texto suministrado por la fuente. Consulta el original para comprobar su cobertura completa."
	} else {
		notice = "Solo tenemos el extracto o enlace. Continúa en el sitio original."
	}
	return View{Article: a, SourceName: source.Name, Notice: notice, ContentHash: domain.ArticleContentHash(a)}, nil
}
func (s *Service) GetSaved(ctx context.Context, id domain.ID) (View, error) {
	saved, e := s.db.GetSavedArticle(ctx, id)
	if e != nil {
		return View{}, e
	}
	a := saved.Article
	if a.BodyHTML != "" {
		a.BodyHTML, e = Sanitize(a.BodyHTML, a.URL)
	}
	return View{Article: a, SourceName: saved.SourceName, Notice: "Copia guardada. Se conserva aunque cambie el artículo original.", ContentHash: domain.ArticleContentHash(a)}, e
}
func (s *Service) extract(ctx context.Context, raw string, r catalog.SiteRecipe) (string, error) {
	u, e := url.Parse(raw)
	if e != nil {
		return "", e
	}
	permitted := false
	for _, d := range r.Domains {
		if u.Hostname() == d {
			permitted = true
		}
	}
	if !permitted {
		return "", nil
	}
	b, _, _, e := sources.Download(ctx, s.client, raw, domain.Validators{}, 2<<20)
	if e != nil {
		return "", e
	}
	root, e := html.Parse(strings.NewReader(string(b)))
	if e != nil {
		return "", e
	}
	body := ""
	var scanJSON func(any)
	scanJSON = func(v any) {
		switch x := v.(type) {
		case map[string]any:
			if text, ok := x["articleBody"].(string); ok {
				body = text
			}
			for _, value := range x {
				scanJSON(value)
			}
		case []any:
			for _, value := range x {
				scanJSON(value)
			}
		}
	}
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "script" {
			for _, a := range n.Attr {
				if a.Key == "type" && a.Val == "application/ld+json" && n.FirstChild != nil {
					var v any
					if json.Unmarshal([]byte(n.FirstChild.Data), &v) == nil {
						scanJSON(v)
					}
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(root)
	if body == "" {
		return "", nil
	}
	return Sanitize(body, raw)
}
