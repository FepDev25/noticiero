package sources

import (
	"context"
	"io"
	"mi-noticiero/internal/catalog"
	"mi-noticiero/internal/domain"
	"net/http"
	"os"
	"strings"
	"testing"
)

func TestDocumentReadsPublisherDatesAndBodyWithoutExecutingScripts(t *testing.T) {
	raw := `<html><head><meta property="og:title" content="Fallback"><script type="application/ld+json">{"@type":"NewsArticle","headline":"New season","datePublished":"2026-11-03T19:00:00Z","dateModified":"2026-11-04T10:00:00Z","description":"Season content","articleBody":"<p>Publisher text</p>"}</script></head><body><h1>Other heading</h1><script>throw new Error('never execute')</script></body></html>`
	d, err := ReadDocument([]byte(raw), "https://example.com/news/one")
	if err != nil || d.Title != "New season" || d.PublishedAt == nil || d.ModifiedAt == nil || d.BodyHTML != "<p>Publisher text</p>" {
		t.Fatalf("%+v %v", d, err)
	}
}
func TestOfficialIndexFiltersNavigationAndDeduplicatesLinks(t *testing.T) {
	calls := 0
	c := client("", 200)
	c.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.URL.Path == "/news/" {
			return clientResponse(r, `<nav><a href="/about">Company history and careers</a></nav><div><a href="/news/a"><img src="x"></a><a href="/news/a"><h2>A new game season</h2><time datetime="2026-11-03T19:00:00Z"></time></a></div><a href="https://outside.example/news/b">External announcement</a>`), nil
		}
		return clientResponse(r, `<h1>A new game season</h1><meta property="article:published_time" content="2026-11-03T19:00:00Z"><article><p>Publisher content.</p></article>`), nil
	})
	a := NewSiteAdapter(c, []catalog.SiteRecipe{{ID: "test", Mode: "news-index", ArticlePath: `^/news/[^/]+$`, Limit: 5, Domains: []string{"example.com"}}})
	r, err := a.Fetch(context.Background(), domain.Source{URL: "https://example.com/news/", RecipeID: "test", Verified: true}, domain.Validators{})
	if err != nil || len(r.Entries) != 1 || r.Entries[0].Article.Title != "A new game season" || r.Entries[0].Article.PublishedAt == nil || calls != 2 {
		t.Fatalf("%+v calls=%d %v", r, calls, err)
	}
}
func ioNop(s string) io.ReadCloser { return io.NopCloser(strings.NewReader(s)) }
func clientResponse(r *http.Request, body string) *http.Response {
	return &http.Response{StatusCode: 200, Header: http.Header{}, Body: ioNop(body), Request: r}
}
func TestGooglePlayExtractsOnlyDeveloperNotesAndCalendarDate(t *testing.T) {
	raw := `<h1>Dream League Soccer 2026</h1><div><div>Updated on</div><div>Sep 14, 2026</div></div><section><header><div><h2>What’s new</h2></div></header><div>New season and player content.<br>Stability fixes.</div></section><section><h2>Ratings and reviews</h2><p>USER REVIEW MUST NOT APPEAR</p></section>`
	a := NewSiteAdapter(client(raw, 200), []catalog.SiteRecipe{{ID: "play", Mode: "google-play", StoreAppID: "com.firsttouchgames.dls7", ExpectedTitle: "Dream League Soccer", Domains: []string{"play.google.com"}}})
	s := domain.Source{URL: "https://play.google.com/store/apps/details?id=com.firsttouchgames.dls7&hl=en&gl=EC", RecipeID: "play", Verified: true}
	r, err := a.Fetch(context.Background(), s, domain.Validators{})
	if err != nil || len(r.Entries) != 1 {
		t.Fatal(r, err)
	}
	v := r.Entries[0].Article
	if v.PublishedAt != nil || v.ModifiedAt == nil || v.ModifiedAt.Format("2006-01-02") != "2026-09-14" || v.DatePrecision != "day" || strings.Contains(v.BodyHTML, "USER REVIEW") || !strings.Contains(v.BodyHTML, "New season") {
		t.Fatalf("wrong developer update %+v", v)
	}
	again, err := a.Fetch(context.Background(), s, domain.Validators{})
	if err != nil || again.Entries[0].ExternalID != r.Entries[0].ExternalID {
		t.Fatal("unstable update identity")
	}
}
func TestHelpCenterUsesUpdatedDateAndRejectsExternalArticles(t *testing.T) {
	raw := `{"articles":[{"id":1,"title":"Minecraft release","html_url":"https://feedback.minecraft.net/hc/en-us/articles/1-release","body":"<p>Official notes</p>","created_at":"2026-10-23T14:53:13Z","updated_at":"2026-10-27T15:58:32Z"},{"id":2,"title":"Draft release","draft":true,"html_url":"https://feedback.minecraft.net/hc/en-us/articles/2"},{"id":3,"title":"Bad link","html_url":"https://outside.example/article"}]}`
	a := NewSiteAdapter(client(raw, 200), []catalog.SiteRecipe{{ID: "mc", Mode: "helpcenter", Domains: []string{"feedback.minecraft.net"}, ArticlePath: `^/hc/en-us/articles/`, Limit: 10}})
	r, err := a.Fetch(context.Background(), domain.Source{URL: "https://feedback.minecraft.net/api/v2/help_center/en-us/sections/1/articles.json", RecipeID: "mc", Verified: true}, domain.Validators{})
	if err != nil || len(r.Entries) != 1 || r.Entries[0].Article.PublishedAt != nil || r.Entries[0].Article.ModifiedAt == nil {
		t.Fatal(r, err)
	}
}
func TestOfficialConnectorRejectsRedirectBeforeContactingOtherDomain(t *testing.T) {
	c := NewHTTPClient()
	outside := false
	c.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host != "example.com" {
			outside = true
		}
		return &http.Response{StatusCode: 302, Header: http.Header{"Location": []string{"https://outside.example/news"}}, Body: ioNop(""), Request: r}, nil
	})
	a := NewSiteAdapter(c, []catalog.SiteRecipe{{ID: "test", Mode: "news-index", ArticlePath: `^/news/`, Domains: []string{"example.com"}}})
	_, err := a.Fetch(context.Background(), domain.Source{URL: "https://example.com/news/", RecipeID: "test", Verified: true}, domain.Validators{})
	if err == nil || outside {
		t.Fatal("unapproved redirect was followed")
	}
}
func TestFeedDecodesDeclaredLatin1(t *testing.T) {
	raw := `<?xml version="1.0" encoding="iso-8859-1"?><rss><channel><item><title>Caf` + "\xe9" + `</title><link>https://example.com/a</link></item></channel></rss>`
	r, err := NewFeedAdapter(client(raw, 200)).Fetch(context.Background(), domain.Source{URL: "https://example.com/feed"}, domain.Validators{})
	if err != nil || len(r.Entries) != 1 || r.Entries[0].Article.Title != "Café" {
		t.Fatal(r, err)
	}
}

func TestDocumentDoesNotTakeRelatedArticleMetadata(t *testing.T) {
	raw := `<script type="application/ld+json">{"@graph":[{"@type":"NewsArticle","url":"https://example.com/news/main","headline":"Main story","datePublished":"2026-11-03T19:00:00Z"},{"@type":"NewsArticle","url":"https://example.com/news/related","headline":"Unrelated story","datePublished":"2026-11-05T19:00:00Z"}]}</script><h1>Main story</h1>`
	d, err := ReadDocument([]byte(raw), "https://example.com/news/main")
	if err != nil || d.Title != "Main story" || d.PublishedAt == nil || d.PublishedAt.Day() != 3 {
		t.Fatal(d, err)
	}
}
func TestOfficialIndexBoundsRequestsEvenWhenMetadataFails(t *testing.T) {
	calls := 0
	c := client("", 200)
	c.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.URL.Path == "/news/" {
			return clientResponse(r, `<a href="/news/a">First news article</a><a href="/news/b">Second news article</a><a href="/news/c">Third news article</a><a href="/news/d">Fourth news article</a>`), nil
		}
		return clientResponse(r, "<html></html>"), nil
	})
	a := NewSiteAdapter(c, []catalog.SiteRecipe{{ID: "test", Mode: "news-index", ArticlePath: `^/news/[^/]+$`, Limit: 2, Domains: []string{"example.com"}}})
	_, err := a.Fetch(context.Background(), domain.Source{URL: "https://example.com/news/", RecipeID: "test", Verified: true}, domain.Validators{})
	if err == nil || calls != 3 {
		t.Fatalf("unbounded metadata requests calls=%d err=%v", calls, err)
	}
}

func TestCapturedOfficialFormats(t *testing.T) {
	raw, err := os.ReadFile("../../testdata/games/google-play-dls.html")
	if err != nil {
		t.Fatal(err)
	}
	a := NewSiteAdapter(client(string(raw), 200), []catalog.SiteRecipe{{ID: "play", Mode: "google-play", StoreAppID: "com.firsttouchgames.dls7", ExpectedTitle: "Dream League Soccer", Domains: []string{"play.google.com"}}})
	r, err := a.Fetch(context.Background(), domain.Source{URL: "https://play.google.com/store/apps/details?id=com.firsttouchgames.dls7&hl=en&gl=EC", RecipeID: "play", Verified: true}, domain.Validators{})
	if err != nil || len(r.Entries) != 1 || r.Entries[0].Article.ModifiedAt == nil || r.Entries[0].Article.ModifiedAt.Format("2006-01-02") != "2026-09-14" {
		t.Fatal(r, err)
	}
	raw, err = os.ReadFile("../../testdata/games/riot-index.html")
	if err != nil {
		t.Fatal(err)
	}
	c := client("", 200)
	c.Transport = roundTrip(func(req *http.Request) (*http.Response, error) {
		if req.URL.Path == "/en-us/news/game-updates/" {
			return clientResponse(req, string(raw)), nil
		}
		return clientResponse(req, "<h1>League of Legends update notes</h1>"), nil
	})
	a = NewSiteAdapter(c, []catalog.SiteRecipe{{ID: "riot", Mode: "news-index", ArticlePath: `^/en-us/news/game-updates/[^/]+/?$`, Limit: 2, Domains: []string{"www.leagueoflegends.com"}}})
	r, err = a.Fetch(context.Background(), domain.Source{URL: "https://www.leagueoflegends.com/en-us/news/game-updates/", RecipeID: "riot", Verified: true}, domain.Validators{})
	if err != nil || len(r.Entries) != 2 || r.Entries[0].Article.PublishedAt == nil || r.Entries[0].Article.PublishedAt.Format("2006-01-02") != "2026-11-03" {
		t.Fatal(r, err)
	}
}

func TestOfficialIndexKeepsPublicDatedLinkWhenArticleIsGated(t *testing.T) {
	c := NewHTTPClient()
	c.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path == "/news/" {
			return clientResponse(r, `<a href="/news/story"><h2>A public announcement</h2><time datetime="2026-11-03T19:00:00Z"></time></a>`), nil
		}
		if r.URL.Path == "/news/story" {
			return &http.Response{StatusCode: 302, Header: http.Header{"Location": []string{"/age-check"}}, Body: ioNop(""), Request: r}, nil
		}
		return clientResponse(r, "<h1>Age check</h1>"), nil
	})
	a := NewSiteAdapter(c, []catalog.SiteRecipe{{ID: "test", Mode: "news-index", ArticlePath: `^/news/[^/]+$`, Domains: []string{"example.com"}}})
	r, err := a.Fetch(context.Background(), domain.Source{URL: "https://example.com/news/", RecipeID: "test", Verified: true}, domain.Validators{})
	if err != nil || len(r.Entries) != 1 || r.Entries[0].Article.PublishedAt == nil || r.Entries[0].Article.URL != "https://example.com/news/story" || r.Entries[0].Article.BodyHTML != "" {
		t.Fatalf("public link lost or gate treated as article: %+v %v", r, err)
	}
}

func TestPublisherHeaderDateBeforeHeadline(t *testing.T) {
	a, e := ReadDocument([]byte(`<header><ul><li class="date">2026.10.26</li></ul><h1>FINAL FANTASY RESONANCE Now Available</h1></header><article><p>Release information.</p></article>`), "https://eu.finalfantasy.com/en-gb/news/2001041/")
	if e != nil || a.PublishedAt == nil || a.PublishedAt.Format("2006-01-02") != "2026-10-26" || a.DatePrecision != "day" {
		t.Fatalf("%+v %v", a, e)
	}
}

func TestFFReleaseDateInHeadlineIsNotPublication(t *testing.T) {
	raw, e := os.ReadFile("../../testdata/games/final-fantasy-header.html")
	if e != nil {
		t.Fatal(e)
	}
	a, e := ReadDocument(raw, "https://eu.finalfantasy.com/en-gb/news/2001020/")
	if e != nil || a.PublishedAt == nil || a.PublishedAt.Format("2006-01-02") != "2026-09-03" || a.DatePrecision != "day" {
		t.Fatalf("wrong publication: %+v %v", a, e)
	}
}
func TestUpdatedOnlyDocumentKeepsDayPrecision(t *testing.T) {
	for _, raw := range []string{`<meta property="article:modified_time" content="2026-10-10"><h1>Game update</h1>`, `<script type="application/ld+json">{"headline":"Game update","dateModified":"2026-10-10"}</script>`} {
		a, e := ReadDocument([]byte(raw), "https://example.com/news/game")
		if e != nil || a.PublishedAt != nil || a.ModifiedAt == nil || a.DatePrecision != "day" {
			t.Fatalf("day lost: %+v %v", a, e)
		}
	}
}
