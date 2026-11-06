package sources

import (
	"context"
	"encoding/json"
	"mi-noticiero/internal/domain"
	"net/http"
	"net/url"
	"time"
)

type guardianAdapter struct {
	client *http.Client
	key    func() (string, error)
}

func NewGuardianAdapter(c *http.Client, key func() (string, error)) Adapter {
	return &guardianAdapter{c, key}
}
func (a *guardianAdapter) Fetch(ctx context.Context, s domain.Source, v domain.Validators) (domain.FetchResult, error) {
	key, e := a.key()
	if e != nil || key == "" {
		return domain.FetchResult{}, &FetchError{Code: "credential_required"}
	}
	u, e := url.Parse(s.URL)
	if e != nil {
		return domain.FetchResult{}, e
	}
	q := u.Query()
	q.Set("api-key", key)
	q.Set("show-fields", "body,trailText")
	q.Set("page-size", "50")
	q.Set("order-by", "newest")
	u.RawQuery = q.Encode()
	b, val, n, e := Download(ctx, a.client, u.String(), v, 5<<20)
	out := domain.FetchResult{Validators: val, NotModified: n, CheckedAt: time.Now().UTC()}
	if e != nil || n {
		return out, e
	}
	var response struct {
		Response struct {
			Status  string `json:"status"`
			Results []struct {
				ID        string `json:"id"`
				Title     string `json:"webTitle"`
				URL       string `json:"webUrl"`
				Published string `json:"webPublicationDate"`
				Fields    struct {
					Body  string `json:"body"`
					Trail string `json:"trailText"`
				} `json:"fields"`
			} `json:"results"`
		} `json:"response"`
	}
	if e = json.Unmarshal(b, &response); e != nil || response.Response.Status != "ok" {
		return out, &FetchError{Code: "invalid_api_response"}
	}
	for _, i := range response.Response.Results {
		u, e := domain.CanonicalURL(i.URL)
		if e != nil {
			continue
		}
		kind := domain.ContentKind("excerpt")
		if i.Fields.Body != "" {
			kind = "body"
		}
		out.Entries = append(out.Entries, domain.Entry{ExternalID: i.ID, Article: domain.Article{PublisherID: s.PublisherID, Title: domain.PlainText(i.Title), URL: u, Excerpt: domain.PlainText(i.Fields.Trail), BodyHTML: i.Fields.Body, PublishedAt: date(i.Published), FirstSeenAt: out.CheckedAt, Language: "en", ContentKind: kind}})
	}
	return out, nil
}
