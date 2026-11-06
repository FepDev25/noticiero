package newspaper

import (
	"bytes"
	"context"
	"image"
	"image/png"
	"io"
	"mi-noticiero/internal/domain"
	"mi-noticiero/internal/store"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const paragraph = "Un párrafo editorial de prueba con información suficiente para comprobar que todo el texto original está presente y que la lectura conserva los detalles de la noticia publicada por la fuente. "

func TestExtractBBCPreservesEditorialParagraphsAndHeadings(t *testing.T) {
	raw := `<html><head><meta property="og:image" content="https://ichef.bbci.co.uk/ace/ws/800/photo.webp"></head><body><main><h1>Título</h1><p data-sticky-nav-anchor="true">` + paragraph + `</p><h2>Un subtítulo importante</h2><p data-sticky-nav-anchor="true">` + paragraph + `Segunda parte.</p><p data-sticky-nav-anchor="true">También puedes seguirnos en nuestras redes</p><figure><img src="https://ichef.bbci.co.uk/ace/ws/800/photo.webp"><figcaption>Una fotografía de la noticia</figcaption><p>Fuente de la imagen, Agencia</p></figure></main><aside><p>Publicidad</p></aside></body></html>`
	got, e := Extract(domain.Article{URL: "https://www.bbc.com/mundo/articles/test"}, []byte(raw))
	if e != nil || !strings.Contains(got.BodyHTML, "Segunda parte") || !strings.Contains(got.BodyHTML, "Un subtítulo importante") {
		t.Fatal(got, e)
	}
	if strings.Contains(got.BodyHTML, "También puedes") || strings.Contains(got.BodyHTML, "Publicidad") {
		t.Fatal(got.BodyHTML)
	}
	if got.ImageURL == "" || got.Credit == "" {
		t.Fatal(got)
	}
}
func TestExtractGuardianPreservesDropCapsAndRejectsRelatedModules(t *testing.T) {
	raw := `<article><div data-gu-name="media"><img src="https://i.guim.co.uk/photo?width=1000"><figcaption>Match. Photograph: Agency</figcaption></div><div class="article-body-commercial-selector"><p><span>M</span>ichael ` + paragraph + `</p><h2>Heading</h2><p>` + paragraph + `</p><aside data-spacefinder-type="RichLink"><p>Related story</p></aside><script>alert(1)</script></div></article>`
	got, e := Extract(domain.Article{URL: "https://www.theguardian.com/football/2026/nov/06/chelsea"}, []byte(raw))
	if e != nil || !strings.Contains(got.BodyHTML, "ichael") || !strings.Contains(got.BodyHTML, "Heading") {
		t.Fatal(got, e)
	}
	for _, bad := range []string{"Related story", "script", "<img"} {
		if strings.Contains(got.BodyHTML, bad) {
			t.Fatal(got.BodyHTML)
		}
	}
	if got.Credit != "Agency" {
		t.Fatal(got.Credit)
	}
}
func TestExtractPrefersCompleteRSSAndRejectsUnsafeOrIncompleteBodies(t *testing.T) {
	full := "<p>" + paragraph + "</p><p>" + paragraph + "Final.</p>"
	a := domain.Article{URL: "https://www.elcomercio.com/actualidad/news/", BodyHTML: full, ContentKind: "body"}
	got, e := Extract(a, []byte(`<meta property="og:image" content="https://media.elcomercio.com/photo.jpg">`))
	if e != nil || got.Method != "rss" || !strings.Contains(got.BodyHTML, "Final") {
		t.Fatal(got, e)
	}
	cases := []struct{ url, body, kind, html string }{
		{"https://example.com/a", full + "<p><a href='/full'>Continue reading…</a></p>", "body", ""},
		{"https://www.bbc.com/mundo/live/test", full, "body", ""},
		{"https://www.theguardian.com/football/live/test", full, "body", ""},
		{"https://www.bbc.com/mundo/articles/test", "", "excerpt", "<main><p>Solo un extracto.</p></main>"},
		{"https://example.com/a", full, "excerpt", ""},
		{"https://www.bbc.com/mundo/articles/test", full, "body", `<script type="application/ld+json">{"@type":"NewsArticle","isAccessibleForFree":false}</script>`},
	}
	for _, tc := range cases {
		_, e = Extract(domain.Article{URL: tc.url, BodyHTML: tc.body, ContentKind: domain.ContentKind(tc.kind)}, []byte(tc.html))
		if e == nil {
			t.Fatalf("accepted incomplete/restricted/live %+v", tc)
		}
	}
}

func TestCompleteRSSPlainTextDoesNotRequireHTMLParagraphs(t *testing.T) {
	body := strings.Repeat("Texto editorial completo de una noticia suministrada por la fuente. ", 10) + "Una nota &lt;literal&gt; al final."
	a := domain.Article{URL: "https://example.com/news", BodyHTML: body, ContentKind: "body"}
	got, e := Extract(a, nil)
	if e != nil || got.Method != "rss" || !strings.HasPrefix(got.BodyHTML, "<p>") || domain.PlainText(got.BodyHTML) != domain.PlainText(body) {
		t.Fatal(got, e)
	}
	if strings.Contains(got.BodyHTML, "<literal>") {
		t.Fatal("plain text became markup", got.BodyHTML)
	}
	a.ContentKind = "excerpt"
	if _, e = Extract(a, nil); e == nil {
		t.Fatal("long plain excerpt accepted as full article")
	}
}

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func response(r *http.Request, body []byte) *http.Response {
	return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(bytes.NewReader(body)), Request: r}
}
func TestImageRasterValidationAndDestinationLimits(t *testing.T) {
	var pngBytes bytes.Buffer
	png.Encode(&pngBytes, image.NewRGBA(image.Rect(0, 0, 800, 500)))
	client := &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) { return response(r, pngBytes.Bytes()), nil })}
	img, e := downloadImage(context.Background(), client, "https://media.elcomercio.com/image.png")
	if e != nil || img.Width != 800 || !strings.HasPrefix(img.DataURL, "data:image/png;base64,") {
		t.Fatal(img, e)
	}
	for _, u := range []string{"http://media.elcomercio.com/a", "https://127.0.0.1/a", "https://example.com/a", "https://media.elcomercio.com:444/a"} {
		if _, e = downloadImage(context.Background(), client, u); e == nil {
			t.Fatal("accepted destination", u)
		}
	}
	client.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
		return response(r, []byte(`<svg xmlns="http://www.w3.org/2000/svg"></svg>`)), nil
	})
	if _, e = downloadImage(context.Background(), client, "https://media.elcomercio.com/a"); e == nil {
		t.Fatal("accepted SVG")
	}
	client.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 302, Header: http.Header{"Location": []string{"https://127.0.0.1/internal"}}, Body: io.NopCloser(strings.NewReader("")), Request: r}, nil
	})
	if _, e = downloadImage(context.Background(), client, "https://media.elcomercio.com/a"); e == nil {
		t.Fatal("accepted redirect")
	}
}
func TestCreateEditionSkipsIncompleteWithoutChangingArticleCache(t *testing.T) {
	db, e := store.Open(filepath.Join(t.TempDir(), "news.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	ctx := context.Background()
	s := domain.Source{ID: "s", PublisherID: "p", Name: "BBC", URL: "https://feeds.bbci.co.uk/mundo/rss.xml", Kind: "feed", Enabled: true, Verified: false}
	db.PutSource(ctx, s)
	db.PutCategory(ctx, domain.Category{ID: "world", Name: "Mundo", Rank: 1})
	db.SetAssignment(ctx, domain.Assignment{SourceID: s.ID, CategoryID: "world"})
	db.Ingest(ctx, s, domain.FetchResult{CheckedAt: time.Now(), Entries: []domain.Entry{{Article: domain.Article{Title: "Complete", URL: "https://www.bbc.com/mundo/articles/good", ContentKind: "excerpt"}}, {Article: domain.Article{Title: "Live", URL: "https://www.bbc.com/mundo/live/bad", ContentKind: "excerpt"}}}})
	client := &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
		return response(r, []byte(`<main><p data-sticky-nav-anchor="true">`+paragraph+`</p><p data-sticky-nav-anchor="true">`+paragraph+`</p></main>`)), nil
	})}
	service := New(db, client)
	edition, e := service.Create(ctx, domain.NewspaperSelection{CategoryIDs: []domain.ID{"world"}, Limit: 12})
	if e != nil || len(edition.Items) != 1 || edition.Omitted != 1 {
		t.Fatal(edition, e)
	}
	original, _ := db.GetArticle(ctx, edition.Items[0].Article.ID)
	if original.BodyHTML != "" {
		t.Fatal("changed cache", original)
	}
	cached, e := db.GetEdition(ctx, edition.ID)
	if e != nil || cached.Items[0].Article.BodyHTML == "" {
		t.Fatal(cached, e)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, e = service.Create(cancelled, domain.NewspaperSelection{}); e == nil {
		t.Fatal("accepted cancellation")
	}
}

func TestLegacyFeedBodyDoesNotNeedSiteConnectorVerification(t *testing.T) {
	for _, kind := range []domain.SourceKind{"feed", "site"} {
		t.Run(string(kind), func(t *testing.T) {
			db, e := store.Open(filepath.Join(t.TempDir(), "news.db"))
			if e != nil {
				t.Fatal(e)
			}
			defer db.Close()
			ctx := context.Background()
			source := domain.Source{ID: "old-source", PublisherID: "publisher", Name: "Fuente instalada", URL: "https://example.com/feed", Kind: kind, Enabled: true, Verified: false}
			if e = db.PutSource(ctx, source); e != nil {
				t.Fatal(e)
			}
			if e = db.PutCategory(ctx, domain.Category{ID: "ecuador", Name: "Ecuador"}); e != nil {
				t.Fatal(e)
			}
			if e = db.SetAssignment(ctx, domain.Assignment{SourceID: source.ID, CategoryID: "ecuador"}); e != nil {
				t.Fatal(e)
			}
			body := "<p>" + paragraph + "</p><p>" + paragraph + "Final del artículo.</p>"
			if e = db.Ingest(ctx, source, domain.FetchResult{CheckedAt: time.Now(), Entries: []domain.Entry{{Article: domain.Article{Title: "Texto completo de una fuente antigua", URL: "https://example.com/news", ContentKind: "body", BodyHTML: body}}}}); e != nil {
				t.Fatal(e)
			}
			client := &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
				t.Fatal("unexpected network", r.URL)
				return nil, context.Canceled
			})}
			edition, e := New(db, client).Create(ctx, domain.NewspaperSelection{SourceIDs: []domain.ID{source.ID}})
			if kind == "site" {
				if e == nil {
					t.Fatal("unverified site connector accepted")
				}
				return
			}
			if e != nil || len(edition.Items) != 1 || !strings.Contains(edition.Items[0].Article.BodyHTML, "Final del artículo") {
				t.Fatal("legacy feed excluded", edition, e)
			}
		})
	}
}
