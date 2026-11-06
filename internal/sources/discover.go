package sources

import (
	"context"
	"golang.org/x/net/html"
	"mi-noticiero/internal/domain"
	"net/http"
	"strings"
)

type DiscoveredFeed struct {
	URL    string `json:"url"`
	Title  string `json:"title"`
	Format string `json:"format"`
}

func Discover(ctx context.Context, c *http.Client, raw string) ([]DiscoveredFeed, error) {
	b, _, _, baseURL, err := DownloadAt(ctx, c, raw, domain.Validators{}, 2<<20)
	if err != nil {
		return nil, err
	}
	root, err := html.Parse(strings.NewReader(string(b)))
	if err != nil {
		return nil, err
	}
	out := []DiscoveredFeed{}
	seen := map[string]bool{}
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "link" {
			attrs := map[string]string{}
			for _, a := range n.Attr {
				attrs[a.Key] = a.Val
			}
			if strings.Contains(attrs["rel"], "alternate") && (strings.Contains(attrs["type"], "rss") || strings.Contains(attrs["type"], "atom") || strings.Contains(attrs["type"], "feed+json")) {
				if u, e := domain.ResolveURL(baseURL, attrs["href"]); e == nil && !seen[u] {
					out = append(out, DiscoveredFeed{u, attrs["title"], attrs["type"]})
					seen[u] = true
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(root)
	if len(out) == 0 {
		if _, err := NewFeedAdapter(c).Fetch(ctx, domain.Source{URL: raw}, domain.Validators{}); err == nil {
			out = append(out, DiscoveredFeed{URL: raw, Title: raw, Format: "feed"})
		}
	}
	return out, nil
}
