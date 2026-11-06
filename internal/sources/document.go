package sources

import (
	"bytes"
	"encoding/json"
	"fmt"
	"golang.org/x/net/html"
	"mi-noticiero/internal/domain"
	"regexp"
	"strings"
	"time"
)

func nodeText(n *html.Node) string {
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(x *html.Node) {
		if x.Type == html.ElementNode && (x.Data == "script" || x.Data == "style" || x.Data == "noscript") {
			return
		}
		if x.Type == html.TextNode {
			b.WriteString(x.Data)
			b.WriteByte(' ')
		}
		for c := x.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return strings.Join(strings.Fields(b.String()), " ")
}
func attribute(n *html.Node, name string) string {
	for _, a := range n.Attr {
		if strings.EqualFold(a.Key, name) {
			return a.Val
		}
	}
	return ""
}
func walkNodes(n *html.Node, fn func(*html.Node)) {
	fn(n)
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		walkNodes(c, fn)
	}
}
func innerHTML(n *html.Node) string {
	var b bytes.Buffer
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		_ = html.Render(&b, c)
	}
	return b.String()
}
func limitedText(s string, max int) string {
	r := []rune(domain.PlainText(s))
	if len(r) > max {
		r = r[:max]
	}
	return string(r)
}
func calendarDate(s string) (*time.Time, string) {
	s = strings.TrimSpace(strings.ReplaceAll(s, "Sept ", "Sep "))
	if t := date(s); t != nil {
		p := ""
		if len(s) == 10 {
			p = "day"
		}
		return t, p
	}
	for _, layout := range []string{"2006.01.02", "Jan 2, 2006", "January 2, 2006", "2 Jan 2006", "2 January 2006"} {
		if t, e := time.Parse(layout, s); e == nil {
			v := t.UTC()
			return &v, "day"
		}
	}
	return nil, ""
}

var calendarPattern = regexp.MustCompile(`(?i)\b(?:\d{4}[.-]\d{2}[.-]\d{2}|\d{1,2} (?:Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec)[a-z]* \d{4}|(?:Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec)[a-z]* \d{1,2}, \d{4})\b`)

func contextDate(n *html.Node) (*time.Time, string) {
	for parent, level := n, 0; parent != nil && level < 4; parent, level = parent.Parent, level+1 {
		// Prefer explicit publisher date nodes to event/release dates in text.
		var tagged *time.Time
		precision := ""
		walkNodes(parent, func(x *html.Node) {
			for _, class := range strings.Fields(attribute(x, "class")) {
				if class == "date" && tagged == nil {
					tagged, precision = calendarDate(nodeText(x))
				}
			}
		})
		if tagged != nil {
			return tagged, precision
		}
		var exact *time.Time
		walkNodes(parent, func(x *html.Node) {
			if exact == nil && x.Data == "time" {
				exact, precision = calendarDate(attribute(x, "datetime"))
			}
		})
		if exact != nil {
			return exact, precision
		}
		if parent.Data == "h1" || parent.Data == "a" {
			continue
		}
		s := nodeText(parent)
		if len(s) > 1000 {
			break
		}
		matches := calendarPattern.FindAllString(s, -1)
		if len(matches) == 1 {
			if t, p := calendarDate(matches[0]); t != nil {
				return t, p
			}
		}
	}
	return nil, ""
}

// ReadDocument reads publisher-provided metadata; it never executes page scripts.
func ReadDocument(raw []byte, baseURL string) (domain.Article, error) {
	out := domain.Article{URL: baseURL}
	root, e := html.Parse(bytes.NewReader(raw))
	if e != nil {
		return out, e
	}
	var h1, pageTitle string
	var jsonObjects []any
	walkNodes(root, func(n *html.Node) {
		if n.Type != html.ElementNode {
			return
		}
		switch n.Data {
		case "h1":
			if h1 == "" {
				h1 = nodeText(n)
			}
		case "title":
			if pageTitle == "" {
				pageTitle = nodeText(n)
			}
		case "meta":
			key := strings.ToLower(first(attribute(n, "property"), attribute(n, "name")))
			value := attribute(n, "content")
			switch key {
			case "og:title":
				out.Title = first(out.Title, value)
			case "og:description", "description":
				out.Excerpt = first(out.Excerpt, value)
			case "article:published_time", "datepublished", "pubdate", "dc.date.issued":
				if out.PublishedAt == nil {
					out.PublishedAt, out.DatePrecision = calendarDate(value)
				}
			case "article:modified_time", "datemodified", "dc.date.modified":
				var p string
				out.ModifiedAt, p = calendarDate(value)
				if out.PublishedAt == nil {
					out.DatePrecision = p
				}
			case "article:tag", "article:section":
				if value != "" {
					out.Topics = append(out.Topics, value)
				}
			}
		case "script":
			if attribute(n, "type") == "application/ld+json" && n.FirstChild != nil {
				var v any
				if json.Unmarshal([]byte(n.FirstChild.Data), &v) == nil {
					jsonObjects = append(jsonObjects, v)
				}
			}
		}
	})
	jsonArticleRead := false
	var scan func(any)
	scan = func(v any) {
		switch x := v.(type) {
		case map[string]any:
			candidateURL, _ := x["url"].(string)
			if candidateURL == "" {
				candidateURL, _ = x["@id"].(string)
			}
			matchesPage := !jsonArticleRead
			if candidateURL != "" {
				resolved, err := domain.ResolveURL(baseURL, candidateURL)
				canonical, _ := domain.CanonicalURL(baseURL)
				matchesPage = err == nil && strings.TrimRight(resolved, "/") == strings.TrimRight(canonical, "/")
			}
			if headline, ok := x["headline"].(string); ok && matchesPage {
				jsonArticleRead = true
				out.Title = headline
				if s, ok := x["description"].(string); ok {
					out.Excerpt = s
				}
				if s, ok := x["datePublished"].(string); ok {
					out.PublishedAt, out.DatePrecision = calendarDate(s)
				}
				if s, ok := x["dateModified"].(string); ok {
					var p string
					out.ModifiedAt, p = calendarDate(s)
					if out.PublishedAt == nil {
						out.DatePrecision = p
					}
				}
				if s, ok := x["articleBody"].(string); ok {
					out.BodyHTML = s
				}
				if s, ok := x["articleSection"].(string); ok {
					out.Topics = append(out.Topics, s)
				}
			}
			for _, value := range x {
				scan(value)
			}
		case []any:
			for _, value := range x {
				scan(value)
			}
		}
	}
	for _, v := range jsonObjects {
		scan(v)
	}
	out.Title = domain.PlainText(first(out.Title, h1, pageTitle))
	out.Excerpt = limitedText(out.Excerpt, 600)
	if out.PublishedAt == nil && out.ModifiedAt == nil {
		seenHeading := false
		walkNodes(root, func(n *html.Node) {
			if n.Data == "h1" {
				seenHeading = true
				if out.PublishedAt == nil {
					// FF portal puts its explicit calendar date before h1 in the same header.
					if n.Parent != nil && n.Parent.Data == "header" {
						out.PublishedAt, out.DatePrecision = contextDate(n)
					}
				}
			}
			if seenHeading && n.Data == "time" && out.PublishedAt == nil {
				out.PublishedAt, out.DatePrecision = calendarDate(attribute(n, "datetime"))
			}
		})
	}
	if out.BodyHTML == "" {
		walkNodes(root, func(n *html.Node) {
			if out.BodyHTML == "" && n.Data == "article" {
				paragraph := false
				headline := false
				walkNodes(n, func(c *html.Node) {
					if c.Data == "h1" {
						headline = true
					}
					if c.Data == "p" && len(nodeText(c)) > 10 {
						paragraph = true
					}
				})
				if paragraph && headline {
					out.BodyHTML = innerHTML(n)
				}
			}
		})
	}
	if len(out.Title) < 5 || strings.EqualFold(out.Title, "Just a moment...") || strings.EqualFold(out.Title, "Access Denied") {
		return out, fmt.Errorf("sin metadatos de artículo")
	}
	return out, nil
}
