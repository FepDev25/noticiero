package main

import (
	"bytes"
	readability "codeberg.org/readeck/go-readability/v2"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
)

type Item struct {
	ID       string `json:"id"`
	Group    string `json:"group"`
	URL      string `json:"url"`
	FinalURL string `json:"finalUrl"`
}

func main() {
	root := "/tmp/mi-noticiero-retro-pilot"
	if len(os.Args) > 1 {
		root = os.Args[1]
	}
	b, e := os.ReadFile(filepath.Join(root, "manifest.json"))
	if e != nil {
		panic(e)
	}
	var items []Item
	json.Unmarshal(b, &items)
	out := []map[string]any{}
	for _, i := range items {
		raw, e := os.ReadFile(filepath.Join(root, i.ID+".html"))
		if e != nil {
			panic(e)
		}
		adapted := adaptedBody(raw, i.Group)
		os.WriteFile(filepath.Join(root, i.ID+".adapted.html"), []byte(adapted), 0600)
		u, _ := url.Parse(i.FinalURL)
		a, e := readability.FromReader(bytes.NewReader(raw), u)
		v := map[string]any{"id": i.ID, "title": a.Title(), "author": a.Byline(), "image": a.ImageURL(), "excerpt": a.Excerpt()}
		if e != nil {
			v["error"] = e.Error()
		}
		var html, text bytes.Buffer
		a.RenderHTML(&html)
		a.RenderText(&text)
		v["textChars"] = len([]rune(text.String()))
		v["htmlBytes"] = html.Len()
		os.WriteFile(filepath.Join(root, i.ID+".readable.html"), html.Bytes(), 0600)
		os.WriteFile(filepath.Join(root, i.ID+".readable.txt"), text.Bytes(), 0600)
		out = append(out, v)
		fmt.Println(i.ID, v["textChars"], a.Title(), e)
	}
	b, _ = json.MarshalIndent(out, "", "  ")
	os.WriteFile(filepath.Join(root, "readability-results.json"), b, 0600)
}
