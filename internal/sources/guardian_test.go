package sources

import (
	"context"
	"mi-noticiero/internal/domain"
	"testing"
)

func TestGuardianNeedsOwnCredential(t *testing.T) {
	a := NewGuardianAdapter(client("{}", 200), func() (string, error) { return "", nil })
	if _, e := a.Fetch(context.Background(), domain.Source{}, domain.Validators{}); e == nil {
		t.Fatal("accepted missing credential")
	}
}
func TestGuardianNormalizesBodyAndDates(t *testing.T) {
	a := NewGuardianAdapter(client(`{"response":{"status":"ok","results":[{"id":"world/a","webTitle":"News","webUrl":"https://www.theguardian.com/world/a","webPublicationDate":"2026-11-06T10:00:00Z","fields":{"body":"<p>Article</p>","trailText":"Extract"}}]}}`, 200), func() (string, error) { return "own-key", nil })
	r, e := a.Fetch(context.Background(), domain.Source{URL: "https://content.guardianapis.com/search", PublisherID: "guardian"}, domain.Validators{})
	if e != nil || len(r.Entries) != 1 || r.Entries[0].Article.BodyHTML == "" || r.Entries[0].Article.PublishedAt == nil {
		t.Fatal(r, e)
	}
}
