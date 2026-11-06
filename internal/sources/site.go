package sources

import (
	"context"
	"golang.org/x/net/html"
	"mi-noticiero/internal/catalog"
	"mi-noticiero/internal/domain"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

type siteAdapter struct {
	mu      sync.Mutex
	cache   map[string]cachedDocument
	client  *http.Client
	recipes []catalog.SiteRecipe
}

func NewSiteAdapter(c *http.Client, r []catalog.SiteRecipe) Adapter {
	return &siteAdapter{client: c, recipes: r, cache: map[string]cachedDocument{}}
}
func (a *siteAdapter) Fetch(ctx context.Context, s domain.Source, v domain.Validators) (domain.FetchResult, error) {
	out := domain.FetchResult{CheckedAt: time.Now().UTC()}
	var recipe *catalog.SiteRecipe
	for _, r := range a.recipes {
		if r.ID == s.RecipeID {
			rr := r
			recipe = &rr
			break
		}
	}
	if recipe == nil || !s.Verified {
		return out, &FetchError{Code: "unverified_connector"}
	}
	if recipe.Mode != "" {
		return a.fetchOfficial(ctx, s, v, *recipe)
	}
	b, val, n, e := Download(ctx, a.client, s.URL, v, 2<<20)
	out.Validators = val
	out.NotModified = n
	if e != nil || n {
		return out, e
	}
	root, e := html.Parse(strings.NewReader(string(b)))
	if e != nil {
		return out, e
	}
	seen := map[string]bool{}
	var walk func(*html.Node, bool)
	walk = func(node *html.Node, inArticle bool) {
		if node.Type == html.ElementNode && node.Data == "article" {
			inArticle = true
		}
		if node.Type == html.ElementNode && node.Data == "a" && inArticle {
			for _, attr := range node.Attr {
				if attr.Key != "href" {
					continue
				}
				u, err := domain.ResolveURL(s.URL, attr.Val)
				if err != nil || seen[u] {
					continue
				}
				parsed, _ := url.Parse(u)
				permitted := false
				for _, host := range recipe.Domains {
					if parsed.Hostname() == host {
						permitted = true
					}
				}
				if !permitted {
					continue
				}
				var text strings.Builder
				var collect func(*html.Node)
				collect = func(n *html.Node) {
					if n.Type == html.TextNode {
						text.WriteString(n.Data)
						text.WriteByte(' ')
					}
					for child := n.FirstChild; child != nil; child = child.NextSibling {
						collect(child)
					}
				}
				collect(node)
				title := strings.Join(strings.Fields(text.String()), " ")
				if len(title) < 15 {
					continue
				}
				seen[u] = true
				out.Entries = append(out.Entries, domain.Entry{ExternalID: u, Article: domain.Article{PublisherID: s.PublisherID, Title: title, URL: u, FirstSeenAt: out.CheckedAt, ContentKind: "link", Language: s.Language}})
			}
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			walk(child, inArticle)
		}
	}
	walk(root, false)
	if len(out.Entries) == 0 {
		return out, &FetchError{Code: "site_structure_changed"}
	}
	return out, nil
}
