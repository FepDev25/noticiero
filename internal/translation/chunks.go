package translation

import (
	"bytes"
	"errors"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
	"strings"
	"unicode"
	"unicode/utf8"
)

func render(n *html.Node) string { var b bytes.Buffer; _ = html.Render(&b, n); return b.String() }
func splitHTML(raw string, max int) ([]string, error) {
	nodes, e := html.ParseFragment(strings.NewReader(raw), &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div})
	if e != nil {
		return nil, e
	}
	out := []string{}
	for _, n := range nodes {
		parts, e := splitNode(n, max)
		if e != nil {
			return nil, e
		}
		out = append(out, parts...)
	}
	return out, nil
}
func splitNode(n *html.Node, max int) ([]string, error) {
	raw := render(n)
	if utf8.RuneCountInString(raw) <= max {
		return []string{raw}, nil
	}
	if max < 16 {
		return nil, errors.New("estructura de noticia demasiado extensa para traducir")
	}
	if n.Type == html.TextNode {
		runes := []rune(n.Data)
		out := []string{}
		for len(runes) > 0 {
			lo, hi := 1, len(runes)
			best := 0
			for lo <= hi {
				mid := (lo + hi) / 2
				if utf8.RuneCountInString(render(&html.Node{Type: html.TextNode, Data: string(runes[:mid])})) <= max {
					best = mid
					lo = mid + 1
				} else {
					hi = mid - 1
				}
			}
			if best == 0 {
				return nil, errors.New("fragmento de texto inválido")
			}
			if best < len(runes) {
				for i := best - 1; i > 0; i-- {
					if unicode.IsSpace(runes[i]) {
						best = i + 1
						break
					}
				}
			}
			out = append(out, render(&html.Node{Type: html.TextNode, Data: string(runes[:best])}))
			runes = runes[best:]
		}
		return out, nil
	}
	copy := *n
	copy.Parent = nil
	copy.FirstChild = nil
	copy.LastChild = nil
	copy.PrevSibling = nil
	copy.NextSibling = nil
	empty := render(&copy)
	cut := strings.LastIndex(empty, "</")
	if cut < 0 {
		return nil, errors.New("elemento demasiado largo para traducir")
	}
	open, close := empty[:cut], empty[cut:]
	capacity := max - utf8.RuneCountInString(open+close)
	if capacity < 16 {
		return nil, errors.New("estructura de noticia demasiado extensa para traducir")
	}
	out := []string{}
	current := ""
	flush := func() {
		if current != "" {
			out = append(out, open+current+close)
			current = ""
		}
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		parts, e := splitNode(c, capacity)
		if e != nil {
			return nil, e
		}
		for _, part := range parts {
			if utf8.RuneCountInString(current+part) > capacity {
				flush()
			}
			current += part
		}
	}
	flush()
	return out, nil
}
