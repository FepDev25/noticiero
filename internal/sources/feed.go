package sources

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"golang.org/x/net/html/charset"
	"html"
	"mi-noticiero/internal/domain"
	"net/http"
	"strings"
	"time"
)

type feedAdapter struct{ client *http.Client }

func NewFeedAdapter(c *http.Client) Adapter { return &feedAdapter{c} }

type rich struct {
	Text  string `xml:",chardata"`
	Inner string `xml:",innerxml"`
	Type  string `xml:"type,attr"`
}
type item struct {
	Categories []struct {
		Text string `xml:",chardata"`
		Term string `xml:"term,attr"`
	} `xml:"category"`
	ID   string `xml:"id"`
	GUID struct {
		Text      string `xml:",chardata"`
		PermaLink string `xml:"isPermaLink,attr"`
	} `xml:"guid"`
	Title string `xml:"title"`
	Links []struct {
		Text string `xml:",chardata"`
		Href string `xml:"href,attr"`
		Rel  string `xml:"rel,attr"`
	} `xml:"link"`
	Description string `xml:"description"`
	Summary     string `xml:"summary"`
	Encoded     string `xml:"encoded"`
	Content     rich   `xml:"content"`
	PubDate     string `xml:"pubDate"`
	Published   string `xml:"published"`
	Updated     string `xml:"updated"`
	Date        string `xml:"date"`
}
type feedXML struct {
	XMLName xml.Name
	Channel *struct {
		Items       []item   `xml:"item"`
		Title       string   `xml:"title"`
		Links       []string `xml:"link"`
		Description string   `xml:"description"`
	} `xml:"channel"`
	Entries []item `xml:"entry"`
	Items   []item `xml:"item"`
	ID      string `xml:"id"`
	Title   string `xml:"title"`
	Updated string `xml:"updated"`
}

func date(s string) *time.Time {
	for _, layout := range []string{time.RFC3339Nano, time.RFC1123Z, time.RFC1123, time.RFC822Z, time.RFC822, "2006-01-02T15:04:05-0700", "2006-01-02 15:04:05", "2006-01-02"} {
		if t, err := time.Parse(layout, strings.TrimSpace(s)); err == nil {
			v := t.UTC()
			return &v
		}
	}
	return nil
}
func first(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
func (a *feedAdapter) Fetch(ctx context.Context, s domain.Source, v domain.Validators) (domain.FetchResult, error) {
	b, val, notModified, baseURL, err := DownloadAt(ctx, a.client, s.URL, v, 5<<20)
	result := domain.FetchResult{Validators: val, NotModified: notModified, CheckedAt: time.Now().UTC()}
	if err != nil || notModified {
		return result, err
	}
	var entries []domain.Entry
	if strings.HasPrefix(strings.TrimSpace(string(b)), "{") {
		var f struct {
			Version string `json:"version"`
			Items   []struct {
				ID, URL, Title string
				Tags           []string `json:"tags"`
				ContentHTML    string   `json:"content_html"`
				ContentText    string   `json:"content_text"`
				Summary        string   `json:"summary"`
				DatePublished  string   `json:"date_published"`
				DateModified   string   `json:"date_modified"`
			} `json:"items"`
		}
		if err = json.Unmarshal(b, &f); err != nil || (f.Version != "https://jsonfeed.org/version/1" && f.Version != "https://jsonfeed.org/version/1.1") || f.Items == nil {
			return result, &FetchError{Code: "invalid_feed", Err: err}
		}
		for _, i := range f.Items {
			entries = append(entries, domain.Entry{ExternalID: i.ID, Article: domain.Article{Title: i.Title, Topics: i.Tags, URL: i.URL, Excerpt: i.Summary, BodyHTML: first(i.ContentHTML, html.EscapeString(i.ContentText)), PublishedAt: date(i.DatePublished), ModifiedAt: date(i.DateModified)}})
		}
	} else {
		var f feedXML
		decoder := xml.NewDecoder(bytes.NewReader(b))
		decoder.CharsetReader = charset.NewReaderLabel
		if err = decoder.Decode(&f); err != nil {
			return result, &FetchError{Code: "invalid_feed", Err: err}
		}
		var items []item
		switch strings.ToLower(f.XMLName.Local) {
		case "rss":
			if f.Channel == nil || (len(f.Channel.Items) == 0 && (strings.TrimSpace(f.Channel.Title) == "" || first(f.Channel.Links...) == "" || strings.TrimSpace(f.Channel.Description) == "")) {
				return result, &FetchError{Code: "invalid_feed"}
			}
			items = f.Channel.Items
		case "feed":
			if f.XMLName.Space != "http://www.w3.org/2005/Atom" || (len(f.Entries) == 0 && (f.ID == "" || f.Title == "" || date(f.Updated) == nil)) {
				return result, &FetchError{Code: "invalid_feed"}
			}
			items = f.Entries
		case "rdf":
			if f.Channel == nil || f.XMLName.Space != "http://www.w3.org/1999/02/22-rdf-syntax-ns#" {
				return result, &FetchError{Code: "invalid_feed"}
			}
			items = f.Items
		default:
			return result, &FetchError{Code: "invalid_feed"}
		}
		for _, i := range items {
			link := ""
			for _, l := range i.Links {
				if l.Rel == "" || l.Rel == "alternate" {
					link = first(l.Href, l.Text)
					if link != "" {
						break
					}
				}
			}
			if link == "" && strings.EqualFold(f.XMLName.Local, "rss") && !strings.EqualFold(strings.TrimSpace(i.GUID.PermaLink), "false") {
				if permalink, e := domain.CanonicalURL(i.GUID.Text); e == nil {
					link = permalink
				}
			}
			topics := []string{}
			for _, category := range i.Categories {
				topics = append(topics, first(category.Term, category.Text))
			}
			body := first(i.Encoded, i.Content.Text)
			if i.Content.Type == "xhtml" {
				body = i.Content.Inner
			}
			entries = append(entries, domain.Entry{ExternalID: first(i.GUID.Text, i.ID), Article: domain.Article{Title: i.Title, Topics: topics, URL: link, Excerpt: first(i.Description, i.Summary), BodyHTML: body, PublishedAt: date(first(i.PubDate, i.Published, i.Date)), ModifiedAt: date(i.Updated)}})
		}
	}
	for _, e := range entries {
		if len(result.Entries) >= 300 {
			break
		}
		u, err := domain.ResolveURL(baseURL, e.Article.URL)
		if err != nil {
			continue
		}
		e.Article.Title = domain.PlainText(e.Article.Title)
		if e.Article.Title == "" {
			continue
		}
		topics := []string{}
		for _, v := range e.Article.Topics {
			if v = strings.TrimSpace(domain.PlainText(v)); v != "" {
				topics = append(topics, v)
			}
		}
		e.Article.Topics = topics
		e.Article.URL = u
		e.Article.PublisherID = s.PublisherID
		e.Article.Language = s.Language
		e.Article.FirstSeenAt = result.CheckedAt
		e.Article.Excerpt = domain.PlainText(e.Article.Excerpt)
		e.Article.ContentKind = "link"
		if e.Article.Excerpt != "" {
			e.Article.ContentKind = "excerpt"
		}
		if strings.TrimSpace(e.Article.BodyHTML) != "" {
			e.Article.ContentKind = "body"
		}
		result.Entries = append(result.Entries, e)
	}
	return result, nil
}
