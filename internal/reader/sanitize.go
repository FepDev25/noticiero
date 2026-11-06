package reader

import (
	"bytes"
	"golang.org/x/net/html"
	"mi-noticiero/internal/domain"
	"strings"
)

var allowed = map[string]bool{"p": true, "div": true, "br": true, "strong": true, "b": true, "em": true, "i": true, "u": true, "s": true, "ul": true, "ol": true, "li": true, "blockquote": true, "h1": true, "h2": true, "h3": true, "h4": true, "pre": true, "code": true, "a": true, "hr": true, "table": true, "tbody": true, "thead": true, "tr": true, "td": true, "th": true, "sup": true, "sub": true}
var blocked = map[string]bool{"script": true, "style": true, "iframe": true, "object": true, "embed": true, "form": true, "input": true, "textarea": true, "button": true, "select": true, "svg": true, "math": true, "link": true, "meta": true, "img": true, "video": true, "audio": true, "source": true}

func Sanitize(raw, base string) (string, error) {
	root, err := html.Parse(strings.NewReader(raw))
	if err != nil {
		return "", err
	}
	clean := &html.Node{Type: html.ElementNode, Data: "div"}
	var walk func(*html.Node, *html.Node)
	walk = func(n, parent *html.Node) {
		if n.Type == html.TextNode {
			parent.AppendChild(&html.Node{Type: html.TextNode, Data: n.Data})
			return
		}
		if n.Type == html.ElementNode && blocked[n.Data] {
			return
		}
		target := parent
		if n.Type == html.ElementNode && allowed[n.Data] {
			target = &html.Node{Type: html.ElementNode, Data: n.Data}
			if n.Data == "a" {
				for _, a := range n.Attr {
					if a.Key == "href" {
						if u, e := domain.ResolveURL(base, a.Val); e == nil {
							target.Attr = []html.Attribute{{Key: "href", Val: u}, {Key: "rel", Val: "noopener noreferrer"}}
						}
					}
				}
			}
			parent.AppendChild(target)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c, target)
		}
	}
	walk(root, clean)
	var out bytes.Buffer
	for c := clean.FirstChild; c != nil; c = c.NextSibling {
		if err = html.Render(&out, c); err != nil {
			return "", err
		}
	}
	return out.String(), nil
}
