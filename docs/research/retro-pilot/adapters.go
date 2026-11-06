package main

import (
	"bytes"
	"golang.org/x/net/html"
	"strings"
)

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}
func walk(n *html.Node, fn func(*html.Node)) {
	fn(n)
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		walk(c, fn)
	}
}
func plain(n *html.Node) string {
	if n.Type == html.TextNode {
		return n.Data
	}
	if n.Data == "script" || n.Data == "style" {
		return ""
	}
	var b strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		b.WriteString(plain(c))
	}
	return b.String()
}
func promo(s string) bool {
	s = strings.TrimSpace(s)
	return strings.HasPrefix(s, "También puedes seguirnos en") || strings.HasPrefix(s, "Y no olvides suscribirte aquí a nuestro newsletter")
}
func clone(n *html.Node) *html.Node {
	if n.Type == html.ElementNode && (n.Data == "script" || n.Data == "style" || n.Data == "iframe" || n.Data == "form" || strings.Contains(attr(n, "data-spacefinder-type"), "RichLink") || strings.Contains(attr(n, "data-spacefinder-type"), "Newsletter") || attr(n, "data-component") == "rich-link") {
		return nil
	}
	c := &html.Node{Type: n.Type, Data: n.Data, DataAtom: n.DataAtom, Namespace: n.Namespace}
	for _, a := range n.Attr {
		if !strings.HasPrefix(strings.ToLower(a.Key), "on") {
			c.Attr = append(c.Attr, a)
		}
	}
	for child := n.FirstChild; child != nil; child = child.NextSibling {
		if q := clone(child); q != nil {
			c.AppendChild(q)
		}
	}
	return c
}
func adaptedBody(raw []byte, group string) string {
	doc, e := html.Parse(bytes.NewReader(raw))
	if e != nil {
		return ""
	}
	var scope *html.Node
	walk(doc, func(n *html.Node) {
		if scope != nil {
			return
		}
		if group == "bbc" && n.Data == "main" {
			scope = n
		}
		if group == "chelsea" && strings.Contains(" "+attr(n, "class")+" ", " article-body-commercial-selector ") {
			scope = n
		}
	})
	if scope == nil {
		return ""
	}
	out := &html.Node{Type: html.ElementNode, Data: "div"}
	if group == "chelsea" {
		if copy := clone(scope); copy != nil {
			out.AppendChild(copy)
		}
	} else {
		walk(scope, func(n *html.Node) {
			if n.Type != html.ElementNode {
				return
			}
			if (n.Data == "p" && attr(n, "data-sticky-nav-anchor") == "true" || n.Data == "h2" || n.Data == "h3") && !promo(plain(n)) {
				if copy := clone(n); copy != nil {
					out.AppendChild(copy)
				}
			}
		})
	}
	var b bytes.Buffer
	for c := out.FirstChild; c != nil; c = c.NextSibling {
		html.Render(&b, c)
	}
	return b.String()
}
