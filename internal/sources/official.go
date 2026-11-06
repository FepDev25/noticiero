package sources

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"golang.org/x/net/html"
	stdhtml "html"
	"mi-noticiero/internal/catalog"
	"mi-noticiero/internal/domain"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

type cachedDocument struct {
	article domain.Article
	at      time.Time
}

func permitted(raw string, domains []string) bool {
	u, e := url.Parse(raw)
	if e != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return false
	}
	for _, host := range domains {
		if strings.EqualFold(u.Hostname(), host) {
			return true
		}
	}
	return false
}
func allowedClient(c *http.Client, domains []string) *http.Client {
	copy := *c
	previous := c.CheckRedirect
	copy.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if !permitted(req.URL.String(), domains) {
			return fmt.Errorf("redirección fuera del dominio autorizado")
		}
		if previous != nil {
			return previous(req, via)
		}
		if len(via) > 3 {
			return fmt.Errorf("demasiadas redirecciones")
		}
		return nil
	}
	return &copy
}
func (a *siteAdapter) fetchOfficial(ctx context.Context, s domain.Source, v domain.Validators, r catalog.SiteRecipe) (domain.FetchResult, error) {
	out := domain.FetchResult{CheckedAt: time.Now().UTC()}
	if !permitted(s.URL, r.Domains) {
		return out, &FetchError{Code: "unverified_connector"}
	}
	client := allowedClient(a.client, r.Domains)
	raw, val, n, base, e := DownloadAt(ctx, client, s.URL, v, 2<<20)
	out.Validators = val
	out.NotModified = n
	if e != nil || n {
		return out, e
	}
	if r.Mode == "google-play" {
		entry, e := playUpdate(raw, base, s, r, out.CheckedAt)
		if e != nil {
			return out, e
		}
		out.Entries = []domain.Entry{entry}
		return out, nil
	}
	re, e := regexp.Compile(r.ArticlePath)
	if e != nil || r.ArticlePath == "" {
		return out, &FetchError{Code: "invalid_recipe", Err: e}
	}
	if r.Mode == "helpcenter" {
		var data struct {
			Articles []struct {
				ID      int64    `json:"id"`
				Title   string   `json:"title"`
				URL     string   `json:"html_url"`
				Body    string   `json:"body"`
				Updated string   `json:"updated_at"`
				Draft   bool     `json:"draft"`
				Labels  []string `json:"label_names"`
			} `json:"articles"`
		}
		if e = json.Unmarshal(raw, &data); e != nil {
			return out, &FetchError{Code: "site_structure_changed", Err: e}
		}
		for _, i := range data.Articles {
			u, e := domain.CanonicalURL(i.URL)
			if e != nil || i.Draft || !permitted(u, r.Domains) {
				continue
			}
			parsed, _ := url.Parse(u)
			if !re.MatchString(parsed.Path) {
				continue
			}
			article := domain.Article{Title: domain.PlainText(i.Title), URL: u, PublisherID: s.PublisherID, Language: s.Language, BodyHTML: i.Body, Excerpt: limitedText(i.Body, 600), ModifiedAt: date(i.Updated), Topics: i.Labels, FirstSeenAt: out.CheckedAt, ContentKind: "body"}
			if article.Title == "" {
				continue
			}
			out.Entries = append(out.Entries, domain.Entry{ExternalID: fmt.Sprint(i.ID), Article: article})
			if len(out.Entries) >= recipeLimit(r) {
				break
			}
		}
	} else if r.Mode == "news-index" {
		root, e := html.Parse(bytes.NewReader(raw))
		if e != nil {
			return out, e
		}
		type candidate struct {
			url, title string
			stamp      *time.Time
			precision  string
		}
		items := []candidate{}
		seen := map[string]bool{}
		walkNodes(root, func(node *html.Node) {
			if node.Type != html.ElementNode || node.Data != "a" {
				return
			}
			if r.CardClass != "" {
				found := false
				for parent := node; parent != nil; parent = parent.Parent {
					for _, class := range strings.Fields(attribute(parent, "class")) {
						if class == r.CardClass {
							found = true
							break
						}
					}
					if found {
						break
					}
				}
				if !found {
					return
				}
			}
			u, e := domain.ResolveURL(base, attribute(node, "href"))
			if e != nil || !permitted(u, r.Domains) || seen[u] {
				return
			}
			parsed, _ := url.Parse(u)
			if !re.MatchString(parsed.Path) {
				return
			}
			title := first(attribute(node, "aria-label"), attribute(node, "title"), nodeText(node))
			if len(strings.TrimSpace(title)) < 15 {
				return
			}
			stamp, p := contextDate(node)
			seen[u] = true
			items = append(items, candidate{u, limitedText(title, 240), stamp, p})
		})
		for index, i := range items {
			if index >= recipeLimit(r) {
				break
			}
			key := i.url
			a.mu.Lock()
			cached, known := a.cache[key]
			a.mu.Unlock()
			article := cached.article
			if !known || time.Since(cached.at) > time.Hour {
				body, _, _, final, e := DownloadAt(ctx, client, i.url, domain.Validators{}, 2<<20)
				if e != nil {
					if i.stamp == nil {
						continue
					}
					article = domain.Article{Title: i.title, URL: i.url}
				} else {
					parsed, _ := url.Parse(final)
					if !permitted(final, r.Domains) || !re.MatchString(parsed.Path) {
						if i.stamp == nil {
							continue
						}
						article = domain.Article{Title: i.title, URL: i.url}
					} else {
						article, e = ReadDocument(body, final)
					}
					if e != nil {
						if i.stamp == nil {
							continue
						}
						article = domain.Article{Title: i.title, URL: i.url}
					}
				}
				a.mu.Lock()
				if len(a.cache) > 512 {
					a.cache = map[string]cachedDocument{}
				}
				a.cache[key] = cachedDocument{article, time.Now()}
				a.mu.Unlock()
			}
			if article.PublishedAt == nil && article.ModifiedAt == nil {
				article.PublishedAt = i.stamp
				article.DatePrecision = i.precision
			}
			article.PublisherID = s.PublisherID
			article.Language = s.Language
			article.FirstSeenAt = out.CheckedAt
			article.ContentKind = "link"
			if article.Excerpt != "" {
				article.ContentKind = "excerpt"
			}
			if article.BodyHTML != "" {
				article.ContentKind = "body"
			}
			out.Entries = append(out.Entries, domain.Entry{ExternalID: article.URL, Article: article})
		}
	} else {
		return out, &FetchError{Code: "invalid_recipe"}
	}
	if len(out.Entries) == 0 {
		return out, &FetchError{Code: "site_structure_changed"}
	}
	return out, nil
}
func recipeLimit(r catalog.SiteRecipe) int {
	if r.Limit < 1 || r.Limit > 20 {
		return 6
	}
	return r.Limit
}
func playUpdate(raw []byte, base string, s domain.Source, r catalog.SiteRecipe, now time.Time) (domain.Entry, error) {
	fail := func() (domain.Entry, error) { return domain.Entry{}, &FetchError{Code: "site_structure_changed"} }
	u, e := url.Parse(base)
	if e != nil || r.StoreAppID == "" || u.Query().Get("id") != r.StoreAppID {
		return fail()
	}
	root, e := html.Parse(bytes.NewReader(raw))
	if e != nil {
		return fail()
	}
	title, notes := "", ""
	var updated *time.Time
	walkNodes(root, func(n *html.Node) {
		if n.Data == "h1" && title == "" {
			title = nodeText(n)
		}
		if n.Data == "h2" && domain.Fold(strings.ReplaceAll(nodeText(n), "’", "'")) == "what's new" {
			for parent := n.Parent; parent != nil; parent = parent.Parent {
				if parent.Data == "section" {
					notes = strings.TrimSpace(strings.TrimPrefix(nodeText(parent), nodeText(n)))
					break
				}
			}
		}
		if n.Type == html.TextNode && strings.TrimSpace(n.Data) == "Updated on" {
			if n.Parent != nil && n.Parent.Parent != nil {
				s := strings.TrimSpace(strings.TrimPrefix(nodeText(n.Parent.Parent), "Updated on"))
				updated, _ = calendarDate(s)
			}
		}
	})
	if !strings.HasPrefix(domain.Fold(title), domain.Fold(r.ExpectedTitle)) || r.ExpectedTitle == "" || notes == "" || len(notes) > 12000 || updated == nil {
		return fail()
	}
	canonical, e := domain.CanonicalURL(base)
	if e != nil {
		return fail()
	}
	article := domain.Article{Title: "Actualización de " + title + " (Android)", URL: canonical, PublisherID: s.PublisherID, Language: s.Language, ModifiedAt: updated, DatePrecision: "day", FirstSeenAt: now, Excerpt: limitedText(notes, 600), BodyHTML: "<p>" + stdhtml.EscapeString(notes) + "</p>", Topics: []string{"Android", "Actualización"}, ContentKind: "body"}
	return domain.Entry{ExternalID: "google-play:" + r.StoreAppID, Article: article}, nil
}
