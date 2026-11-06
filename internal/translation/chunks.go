package translation

import (
	"bytes"
	"errors"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
	"strconv"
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
	next := 0
	for _, n := range nodes {
		markNodes(n, &next)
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

const markerAttribute = "data-mi-translation-node"

func markerID(n *html.Node) string {
	for _, a := range n.Attr {
		if a.Key == markerAttribute {
			return a.Val
		}
	}
	return ""
}
func markNodes(n *html.Node, next *int) {
	if n.Type == html.ElementNode {
		*next++
		n.Attr = append(n.Attr, html.Attribute{Key: markerAttribute, Val: strconv.Itoa(*next)})
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		markNodes(c, next)
	}
}
func fragmentNodes(raw string) ([]*html.Node, error) {
	return html.ParseFragment(strings.NewReader(raw), &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div})
}
func markerSet(raw string) map[string]int {
	nodes, e := fragmentNodes(raw)
	out := map[string]int{}
	if e != nil {
		return out
	}
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if id := markerID(n); id != "" {
			out[n.Data+":"+id]++
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	for _, n := range nodes {
		walk(n)
	}
	return out
}

// A split ancestor is represented in multiple requests. Merge only copies of
// that exact original node, so list numbering, rows, cells and paragraphs survive.
func joinHTML(parts []string) (string, error) {
	nodes, e := fragmentNodes(strings.Join(parts, ""))
	if e != nil {
		return "", e
	}
	root := &html.Node{Type: html.ElementNode, Data: "div"}
	for _, n := range nodes {
		root.AppendChild(n)
	}
	mergeFragments(root)
	var clean func(*html.Node)
	clean = func(n *html.Node) {
		attrs := n.Attr[:0]
		for _, a := range n.Attr {
			if a.Key != markerAttribute {
				attrs = append(attrs, a)
			}
		}
		n.Attr = attrs
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			clean(c)
		}
	}
	clean(root)
	var b strings.Builder
	for c := root.FirstChild; c != nil; c = c.NextSibling {
		b.WriteString(render(c))
	}
	return b.String(), nil
}
func mergeFragments(parent *html.Node) {
	for n := parent.FirstChild; n != nil; {
		next := n.NextSibling
		candidate := next
		for candidate != nil && candidate.Type == html.TextNode && strings.TrimSpace(candidate.Data) == "" {
			candidate = candidate.NextSibling
		}
		if candidate != nil && n.Type == html.ElementNode && candidate.Data == n.Data && markerID(n) != "" && markerID(candidate) == markerID(n) {
			for n.NextSibling != candidate {
				parent.RemoveChild(n.NextSibling)
			}
			for candidate.FirstChild != nil {
				c := candidate.FirstChild
				candidate.RemoveChild(c)
				n.AppendChild(c)
			}
			parent.RemoveChild(candidate)
			continue
		}
		mergeFragments(n)
		n = next
	}
}
