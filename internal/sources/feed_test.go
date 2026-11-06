package sources

import (
	"context"
	"errors"
	"io"
	"mi-noticiero/internal/domain"
	"net/http"
	"strings"
	"testing"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func client(body string, status int) *http.Client {
	return &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: status, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
	})}
}

func TestFeedRejectsHTML200(t *testing.T) {
	_, err := NewFeedAdapter(client("<html><body>home</body></html>", 200)).Fetch(context.Background(), domain.Source{URL: "https://example.com/feed"}, domain.Validators{})
	if err == nil {
		t.Fatal("accepted HTML")
	}
}
func TestFeedParsesRSSAndAtom(t *testing.T) {
	for _, raw := range []string{`<rss><channel><item><guid>1</guid><title>Política</title><link>/a?id=2</link><description>&lt;p&gt;Extracto&lt;/p&gt;</description><pubDate>Fri, 06 Nov 2026 08:00:00 -0500</pubDate></item></channel></rss>`, `<feed xmlns="http://www.w3.org/2005/Atom"><entry><id>1</id><title>Política</title><link href="/a?id=2"/><summary>Extracto</summary><published>2026-11-06T13:00:00Z</published></entry></feed>`} {
		r, err := NewFeedAdapter(client(raw, 200)).Fetch(context.Background(), domain.Source{URL: "https://example.com/feed", PublisherID: "p", Language: "es"}, domain.Validators{})
		if err != nil {
			t.Fatalf("%v (cause: %v)", err, errors.Unwrap(err))
		}
		if len(r.Entries) != 1 {
			t.Fatal(r)
		}
		a := r.Entries[0].Article
		if a.URL != "https://example.com/a?id=2" || a.PublishedAt == nil || a.Excerpt != "Extracto" || a.ContentKind != "excerpt" {
			t.Fatalf("bad article: %+v", a)
		}
	}
}
func TestFeed304PreservesValidators(t *testing.T) {
	r, err := NewFeedAdapter(client("", 304)).Fetch(context.Background(), domain.Source{URL: "https://example.com/feed"}, domain.Validators{ETag: "abc"})
	if err != nil || !r.NotModified || r.Validators.ETag != "abc" {
		t.Fatalf("%+v %v", r, err)
	}
}
func TestDiscoveryResolvesRelativeFeedURL(t *testing.T) {
	f, err := Discover(context.Background(), client(`<html><head><link rel="alternate" type="application/atom+xml" href="/feed.xml"></head></html>`, 200), "https://example.com/")
	if err != nil || len(f) != 1 || f[0].URL != "https://example.com/feed.xml" {
		t.Fatalf("%+v %v", f, err)
	}
}
func TestCanonicalURLKeepsArticleParameters(t *testing.T) {
	a, _ := domain.CanonicalURL("https://example.com/?id=1&utm_source=x#part")
	b, _ := domain.CanonicalURL("https://example.com/?id=2")
	if a != "https://example.com/?id=1" || a == b {
		t.Fatal(a, b)
	}
}

func TestFeedResolvesLinksAgainstRedirectDestination(t *testing.T) {
	c := NewHTTPClient()
	c.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host == "old.example.com" {
			return &http.Response{StatusCode: 302, Header: http.Header{"Location": []string{"https://news.example.com/path/feed"}}, Body: io.NopCloser(strings.NewReader("")), Request: r}, nil
		}
		return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(`<rss><channel><item><title>News</title><link>article</link></item></channel></rss>`)), Request: r}, nil
	})
	r, e := NewFeedAdapter(c).Fetch(context.Background(), domain.Source{URL: "https://old.example.com/root/feed"}, domain.Validators{})
	if e != nil || len(r.Entries) != 1 || r.Entries[0].Article.URL != "https://news.example.com/path/article" {
		t.Fatal(r, e)
	}
}

func TestRSSPermalinkGUIDsWithoutLinksStayDistinct(t *testing.T) {
	raw := `<rss><channel><item><guid isPermaLink="true">https://example.com/a</guid><title>A</title></item><item><guid>https://example.com/b</guid><title>B</title></item><item><guid isPermaLink="false">https://example.com/not-an-article</guid><title>C</title></item><item><guid>opaque-id</guid><title>D</title></item></channel></rss>`
	r, e := NewFeedAdapter(client(raw, 200)).Fetch(context.Background(), domain.Source{URL: "https://example.com/feed"}, domain.Validators{})
	if e != nil || len(r.Entries) != 2 || r.Entries[0].Article.URL != "https://example.com/a" || r.Entries[1].Article.URL != "https://example.com/b" {
		t.Fatal(r, e)
	}
}
func TestFeedRejectsMissingStructureButAcceptsEmptyChannel(t *testing.T) {
	for _, raw := range []string{`<rss/>`, `<rss><error>maintenance</error></rss>`, `<rss><channel><error>maintenance</error></channel></rss>`, `<feed/>`, `<rss><channel>`, `{"version":"https://jsonfeed.org/version/1.1"}`} {
		if _, e := NewFeedAdapter(client(raw, 200)).Fetch(context.Background(), domain.Source{URL: "https://example.com/feed"}, domain.Validators{}); e == nil {
			t.Fatalf("accepted invalid structure %s", raw)
		}
	}
	for _, raw := range []string{`<rss><channel><title>Empty</title><link>https://example.com</link><description>No posts</description></channel></rss>`, `{"version":"https://jsonfeed.org/version/1.1","items":[]}`} {
		r, e := NewFeedAdapter(client(raw, 200)).Fetch(context.Background(), domain.Source{URL: "https://example.com/feed"}, domain.Validators{})
		if e != nil || len(r.Entries) != 0 {
			t.Fatal(r, e)
		}
	}
}

// El Universo includes both a website link and an Atom self link, even when empty.
func TestEmptyRSSWithAtomSelfLinkIsValid(t *testing.T) {
	for _, links := range []string{
		`<link>https://example.com</link><atom:link href="https://example.com/feed" rel="self" type="application/rss+xml"/>`,
		`<atom:link href="https://example.com/feed" rel="self" type="application/rss+xml"/><link>https://example.com</link>`,
	} {
		raw := `<rss xmlns:atom="http://www.w3.org/2005/Atom"><channel><title>News</title>` + links + `<description>News feed</description></channel></rss>`
		r, err := NewFeedAdapter(client(raw, 200)).Fetch(context.Background(), domain.Source{URL: "https://example.com/feed"}, domain.Validators{})
		if err != nil || len(r.Entries) != 0 {
			t.Fatalf("valid empty RSS rejected: entries=%d err=%v", len(r.Entries), err)
		}
	}
}

func TestFeedPreservesPublisherTopics(t *testing.T) {
	for name, raw := range map[string]string{
		"rss":  `<rss><channel><item><title>A</title><link>https://example.com/a</link><category>Manga</category><category>Anime</category><category> </category></item></channel></rss>`,
		"atom": `<feed xmlns="http://www.w3.org/2005/Atom"><entry><title>A</title><link href="https://example.com/a"/><category term="Manga"/><category term="Anime"/></entry></feed>`,
		"json": `{"version":"https://jsonfeed.org/version/1.1","items":[{"id":"a","url":"https://example.com/a","title":"A","tags":["Manga","Anime",""]}]}`,
	} {
		t.Run(name, func(t *testing.T) {
			r, err := NewFeedAdapter(client(raw, 200)).Fetch(context.Background(), domain.Source{URL: "https://example.com/feed"}, domain.Validators{})
			if err != nil {
				t.Fatal(err)
			}
			if len(r.Entries) != 1 || len(r.Entries[0].Article.Topics) != 2 || r.Entries[0].Article.Topics[0] != "Manga" {
				t.Fatalf("publisher tags lost: %+v", r)
			}
		})
	}
}
