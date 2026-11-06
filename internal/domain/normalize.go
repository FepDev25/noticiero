package domain

import (
	"errors"
	"golang.org/x/net/html"
	"golang.org/x/text/unicode/norm"
	"net/url"
	"strings"
	"unicode"
)

func CanonicalURL(raw string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil {
		return "", errors.New("URL http/https inválida")
	}
	u.Fragment = ""
	u.Host = strings.ToLower(u.Host)
	q := u.Query()
	for k := range q {
		if strings.HasPrefix(strings.ToLower(k), "utm_") || k == "fbclid" || k == "gclid" {
			q.Del(k)
		}
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}
func ResolveURL(base, raw string) (string, error) {
	if strings.TrimSpace(raw) == "" {
		return "", errors.New("enlace vacío")
	}
	b, err := url.Parse(base)
	if err != nil {
		return "", err
	}
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return "", err
	}
	return CanonicalURL(b.ResolveReference(u).String())
}
func Fold(s string) string {
	var b strings.Builder
	for _, r := range norm.NFD.String(strings.ToLower(s)) {
		if !unicode.Is(unicode.Mn, r) {
			b.WriteRune(r)
		}
	}
	return norm.NFC.String(b.String())
}
func PlainText(s string) string {
	root, err := html.Parse(strings.NewReader(s))
	if err != nil {
		return strings.TrimSpace(s)
	}
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && (n.Data == "script" || n.Data == "style") {
			return
		}
		if n.Type == html.TextNode {
			b.WriteString(n.Data)
			b.WriteByte(' ')
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(root)
	return strings.Join(strings.Fields(b.String()), " ")
}
func Match(rule Rule, title, excerpt string) bool {
	if len(rule.Terms) == 0 {
		return true
	}
	s := Fold(title + " " + excerpt)
	for _, term := range rule.Terms {
		if v := strings.TrimSpace(Fold(term)); v != "" && strings.Contains(s, v) {
			return true
		}
	}
	return false
}
