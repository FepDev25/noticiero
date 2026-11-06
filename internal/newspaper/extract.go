package newspaper

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"mi-noticiero/internal/domain"
	"mi-noticiero/internal/reader"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/net/html"
)

type Extracted struct{ BodyHTML, Method, ImageURL, Caption, Credit string }

func attribute(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}
func visit(n *html.Node, f func(*html.Node)) {
	if n == nil {
		return
	}
	f(n)
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		visit(c, f)
	}
}
func first(n *html.Node, p func(*html.Node) bool) *html.Node {
	var found *html.Node
	visit(n, func(x *html.Node) {
		if found == nil && p(x) {
			found = x
		}
	})
	return found
}
func nodeText(n *html.Node) string {
	var b strings.Builder
	visit(n, func(x *html.Node) {
		if x.Type == html.TextNode {
			b.WriteString(x.Data)
		}
	})
	return strings.Join(strings.Fields(b.String()), " ")
}
func class(n *html.Node, c string) bool {
	return strings.Contains(" "+attribute(n, "class")+" ", " "+c+" ")
}
func element(n *html.Node, tag string) bool { return n.Type == html.ElementNode && n.Data == tag }
func renderNode(n *html.Node) string {
	if n == nil {
		return ""
	}
	var b bytes.Buffer
	_ = html.Render(&b, n)
	return b.String()
}
func restricted(root *html.Node) bool {
	var result bool
	var scan func(any)
	scan = func(v any) {
		switch x := v.(type) {
		case map[string]any:
			if value, ok := x["isAccessibleForFree"]; ok && (value == false || value == "false") {
				result = true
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
	visit(root, func(n *html.Node) {
		if element(n, "script") && attribute(n, "type") == "application/ld+json" && n.FirstChild != nil {
			var v any
			if json.Unmarshal([]byte(n.FirstChild.Data), &v) == nil {
				scan(v)
			}
		}
	})
	return result
}
func isLive(raw string) bool {
	u, e := url.Parse(raw)
	if e != nil {
		return true
	}
	p := strings.ToLower(u.Path)
	return strings.Contains(p, "/live/") || strings.Contains(p, "/en-vivo/") || strings.Contains(p, "/live-news/")
}
func enoughBody(raw string) bool {
	if len(raw) > 200000 || utf8.RuneCountInString(domain.PlainText(raw)) < 300 {
		return false
	}
	root, _ := html.Parse(strings.NewReader(raw))
	paragraphs := 0
	visit(root, func(n *html.Node) {
		if element(n, "p") && utf8.RuneCountInString(nodeText(n)) >= 40 {
			paragraphs++
		}
	})
	return paragraphs >= 2
}

func completeRSS(raw string) bool {
	if !enoughBody(raw) && !plainRSS(raw) {
		return false
	}
	root, _ := html.Parse(strings.NewReader(raw))
	truncated := false
	visit(root, func(n *html.Node) {
		if !element(n, "a") {
			return
		}
		text := domain.Fold(nodeText(n))
		for _, marker := range []string{"continue reading", "read more", "leer mas", "seguir leyendo", "continua leyendo", "sigue leyendo", "suscribete para"} {
			if strings.HasPrefix(text, marker) {
				truncated = true
			}
		}
	})
	return !truncated
}

// Some full-content feeds supply a single plain-text body, without HTML blocks.
// Its source-declared content kind is checked separately; a long excerpt must
// never become eligible just because it is long or lacks markup.
func plainRSS(raw string) bool {
	if len(raw) > 200000 || utf8.RuneCountInString(domain.PlainText(raw)) < 300 {
		return false
	}
	root, e := html.Parse(strings.NewReader(raw))
	if e != nil {
		return false
	}
	plain := true
	visit(root, func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data != "html" && n.Data != "head" && n.Data != "body" {
			plain = false
		}
	})
	return plain
}
func promo(s string) bool {
	return strings.HasPrefix(s, "También puedes seguirnos en") || strings.HasPrefix(s, "Y no olvides suscribirte aquí a nuestro newsletter")
}
func cloneEditorial(n *html.Node) *html.Node {
	if n.Type == html.ElementNode && (n.Data == "script" || n.Data == "style" || n.Data == "iframe" || n.Data == "form" || strings.Contains(attribute(n, "data-spacefinder-type"), "RichLink") || strings.Contains(attribute(n, "data-spacefinder-type"), "Newsletter") || attribute(n, "data-component") == "rich-link") {
		return nil
	}
	out := &html.Node{Type: n.Type, Data: n.Data, DataAtom: n.DataAtom, Namespace: n.Namespace}
	out.Attr = append(out.Attr, n.Attr...)
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if copy := cloneEditorial(c); copy != nil {
			out.AppendChild(copy)
		}
	}
	return out
}

// Extract accepts source-supplied RSS bodies or explicit editorial containers from
// the three pilot publishers. Unknown HTML layouts fail closed rather than falling
// back to navigation text or treating an arbitrary excerpt as a complete article.
func Extract(a domain.Article, raw []byte) (Extracted, error) {
	if isLive(a.URL) {
		return Extracted{}, errors.New("seguimiento en directo")
	}
	root, e := html.Parse(bytes.NewReader(raw))
	if e != nil {
		return Extracted{}, e
	}
	if restricted(root) {
		return Extracted{}, errors.New("contenido con acceso restringido")
	}
	liveMetadata := false
	visit(root, func(n *html.Node) {
		if element(n, "script") && attribute(n, "type") == "application/ld+json" && n.FirstChild != nil && strings.Contains(n.FirstChild.Data, "LiveBlogPosting") {
			liveMetadata = true
		}
	})
	if liveMetadata {
		return Extracted{}, errors.New("seguimiento en directo")
	}
	out := Extracted{}
	u, e := url.Parse(a.URL)
	if e != nil {
		return out, e
	}
	var scope *html.Node
	switch strings.ToLower(u.Hostname()) {
	case "www.bbc.com", "www.bbc.co.uk", "bbc.com", "bbc.co.uk":
		main := first(root, func(n *html.Node) bool { return element(n, "main") })
		if main != nil {
			scope = &html.Node{Type: html.ElementNode, Data: "div"}
			visit(main, func(n *html.Node) {
				if n.Type == html.ElementNode && (n.Data == "p" && attribute(n, "data-sticky-nav-anchor") == "true" || n.Data == "h2" || n.Data == "h3") && !promo(nodeText(n)) {
					if c := cloneEditorial(n); c != nil {
						scope.AppendChild(c)
					}
				}
			})
		}
		out.Method = "html-bbc"
		media := first(main, func(n *html.Node) bool { return element(n, "figure") })
		readMedia(&out, media, a.URL)
		if media != nil {
			credit := first(media, func(n *html.Node) bool {
				return n.Type == html.ElementNode && strings.HasPrefix(nodeText(n), "Fuente de la imagen") && len(nodeText(n)) < 250
			})
			if credit != nil {
				out.Credit = nodeText(credit)
			}
		}
	case "www.theguardian.com", "theguardian.com":
		scope = first(root, func(n *html.Node) bool { return class(n, "article-body-commercial-selector") })
		if scope == nil {
			scope = first(root, func(n *html.Node) bool { return attribute(n, "data-gu-name") == "body" })
		}
		out.Method = "html-guardian"
		media := first(root, func(n *html.Node) bool { return attribute(n, "data-gu-name") == "media" })
		readMedia(&out, media, a.URL)
		for _, label := range []string{"Photograph:", "Composite:"} {
			if parts := strings.SplitN(out.Caption, label, 2); len(parts) == 2 {
				out.Credit = strings.TrimSpace(parts[1])
				break
			}
		}
	case "www.elcomercio.com", "elcomercio.com":
		scope = first(root, func(n *html.Node) bool { return class(n, "noscript__content") })
		out.Method = "html-comercio"
	}
	if out.ImageURL == "" {
		meta := first(root, func(n *html.Node) bool { return element(n, "meta") && attribute(n, "property") == "og:image" })
		if meta != nil {
			out.ImageURL, _ = domain.ResolveURL(a.URL, attribute(meta, "content"))
		}
	}
	if out.ImageURL == "" {
		feed, _ := html.Parse(strings.NewReader(a.BodyHTML))
		readMedia(&out, feed, a.URL)
	}
	plainFeed := false
	if a.ContentKind == "body" && completeRSS(a.BodyHTML) {
		out.BodyHTML, e = reader.Sanitize(a.BodyHTML, a.URL)
		out.Method = "rss"
		plainFeed = plainRSS(a.BodyHTML)
		if plainFeed {
			out.BodyHTML = "<p>" + out.BodyHTML + "</p>"
		}
	} else if scope != nil {
		out.BodyHTML, e = reader.Sanitize(renderNode(cloneEditorial(scope)), a.URL)
	} else {
		return out, errors.New("no hay un cuerpo editorial verificable")
	}
	if e != nil || (!plainFeed && !enoughBody(out.BodyHTML)) {
		return Extracted{}, errors.New("el cuerpo editorial está incompleto o es demasiado breve")
	}
	return out, nil
}

var pathWidth = regexp.MustCompile(`/(?:ws|standard)/(\d+)/`)

func readMedia(out *Extracted, media *html.Node, base string) {
	if media == nil {
		return
	}
	caption := first(media, func(n *html.Node) bool { return element(n, "figcaption") })
	if caption != nil {
		out.Caption = nodeText(caption)
	}
	type choice struct {
		width float64
		url   string
	}
	var choices []choice
	visit(media, func(n *html.Node) {
		if !element(n, "img") && !element(n, "source") {
			return
		}
		src := attribute(n, "srcset")
		if src == "" {
			src = attribute(n, "src")
		}
		for _, part := range strings.Split(src, ", ") {
			fields := strings.Fields(part)
			if len(fields) == 0 {
				continue
			}
			resolved, e := domain.ResolveURL(base, fields[0])
			if e != nil {
				continue
			}
			u, _ := url.Parse(resolved)
			w, _ := strconv.ParseFloat(u.Query().Get("width"), 64)
			dpr, _ := strconv.ParseFloat(u.Query().Get("dpr"), 64)
			if dpr > 0 {
				w *= dpr
			}
			if m := pathWidth.FindStringSubmatch(resolved); w == 0 && len(m) > 1 {
				w, _ = strconv.ParseFloat(m[1], 64)
			}
			if len(fields) > 1 && strings.HasSuffix(fields[1], "w") {
				w, _ = strconv.ParseFloat(strings.TrimSuffix(fields[1], "w"), 64)
			}
			choices = append(choices, choice{w, resolved})
		}
	})
	best := choice{}
	adequate := false
	for _, c := range choices {
		if c.width >= 800 && c.width <= 1800 {
			if !adequate || c.width < best.width {
				best = c
				adequate = true
			}
		} else if !adequate && (best.url == "" || c.width > best.width) {
			best = c
		}
	}
	out.ImageURL = best.url
}

func safeURL(raw, kind string) error {
	u, e := url.Parse(raw)
	if e != nil || u.Scheme != "https" || u.User != nil || (u.Port() != "" && u.Port() != "443") {
		return errors.New("destino HTTPS inválido")
	}
	allowed := map[string]bool{}
	if kind == "image" {
		for _, h := range []string{"media.elcomercio.com", "ichef.bbci.co.uk", "i.guim.co.uk"} {
			allowed[h] = true
		}
	} else {
		for _, h := range []string{"www.elcomercio.com", "elcomercio.com", "www.bbc.com", "bbc.com", "www.bbc.co.uk", "bbc.co.uk", "www.theguardian.com", "theguardian.com"} {
			allowed[h] = true
		}
	}
	if !allowed[strings.ToLower(u.Hostname())] {
		return fmt.Errorf("destino sin conector de %s", kind)
	}
	return nil
}
