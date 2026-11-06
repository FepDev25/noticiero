package app

import (
	"context"
	"encoding/json"
	"io"
	"mi-noticiero/internal/domain"
	"mi-noticiero/internal/translation"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestNewspaperRPCAndFrozenTranslation(t *testing.T) {
	t.Setenv("GOOGLE_TRANSLATE_API_KEY", "")
	s := serviceForTest(t)
	ctx := context.Background()
	sources, _ := s.DB.ListSources(ctx)
	source := sources[0]
	source.Verified = true
	s.DB.PutSource(ctx, source)
	body := "<p>Hello " + strings.Repeat("complete editorial text with details. ", 12) + "</p><p>Hello " + strings.Repeat("a second paragraph with more details. ", 12) + "</p>"
	s.DB.Ingest(ctx, source, domain.FetchResult{CheckedAt: time.Now(), Entries: []domain.Entry{{Article: domain.Article{Title: "Hello", URL: "https://example.com/edition", Language: "en", ContentKind: "body", BodyHTML: body}}}})
	raw := s.Dispatch(`{"id":1,"method":"newspaperCreate","args":{"token":"test","selection":{"categoryIds":["ecuador"],"limit":12}}}`)
	var response struct {
		Error  string                  `json:"error"`
		Result domain.NewspaperEdition `json:"result"`
	}
	if e := json.Unmarshal([]byte(raw), &response); e != nil || response.Error != "" || len(response.Result.Items) != 1 {
		t.Fatal(raw, e)
	}
	edition := response.Result
	id := edition.Items[0].Article.ID
	if e := s.DB.SetContent(ctx, id, "<p>Changed</p>", "body"); e != nil {
		t.Fatal(e)
	}
	s.SetCredential("google-translate", "private-newspaper-test")
	s.client.Transport = fixtureTransport(func(r *http.Request) (*http.Response, error) {
		var q struct {
			Q []string `json:"q"`
		}
		json.NewDecoder(r.Body).Decode(&q)
		translations := []map[string]string{}
		for _, text := range q.Q {
			if strings.Contains(text, "Changed") {
				t.Error("translated live cache")
			}
			translations = append(translations, map[string]string{"translatedText": strings.ReplaceAll(text, "Hello", "Hola")})
		}
		b, _ := json.Marshal(map[string]any{"data": map[string]any{"translations": translations}})
		return &http.Response{StatusCode: 200, Header: http.Header{}, Request: r, Body: io.NopCloser(strings.NewReader(string(b)))}, nil
	})
	s.translator = translation.New(s.DB, s.client, s.translationKey)
	out, e := s.TranslateNewspaper(edition.ID, id, edition.Items[0].ContentHash)
	if e != nil || out.View.Article.Title != "Hola" {
		t.Fatal(out, e)
	}
	persisted, _ := s.DB.GetEdition(ctx, edition.ID)
	if persisted.Items[0].Article.BodyHTML != body {
		t.Fatal("mutated edition")
	}
	if _, e = s.TranslateNewspaper(edition.ID, id, "wrong-revision"); e == nil {
		t.Fatal("accepted wrong revision")
	}
	keep := s.Dispatch(`{"id":2,"method":"newspaperKeep","args":{"id":"` + string(edition.ID) + `","enabled":true}}`)
	if strings.Contains(keep, `"error"`) {
		t.Fatal(keep)
	}
	list := s.Dispatch(`{"id":3,"method":"newspaperList"}`)
	if !strings.Contains(list, `"kept":true`) || strings.Contains(list, "private-newspaper-test") || strings.Contains(list, "bodyHtml") {
		t.Fatal(list)
	}
}

func TestNewspaperCancellationStopsTranslationRequest(t *testing.T) {
	t.Setenv("GOOGLE_TRANSLATE_API_KEY", "")
	s := serviceForTest(t)
	ctx := context.Background()
	s.SetCredential("google-translate", "private-cancellation-test")
	a := domain.Article{ID: "story", Title: "Hello", URL: "https://example.com/story", Language: "en", BodyHTML: "<p>" + strings.Repeat("Hello editorial text. ", 2000) + "</p>", ContentKind: "body"}
	hash := domain.ArticleContentHash(a)
	if e := s.DB.PutEdition(ctx, domain.NewspaperEdition{ID: "cancel-edition", CreatedAt: time.Now(), Items: []domain.NewspaperItem{{Article: a, SourceName: "Medio", Section: "Ecuador", ContentHash: hash}}}, nil); e != nil {
		t.Fatal(e)
	}
	started := make(chan struct{}, 4)
	s.client.Transport = fixtureTransport(func(r *http.Request) (*http.Response, error) {
		started <- struct{}{}
		<-r.Context().Done()
		return nil, r.Context().Err()
	})
	s.translator = translation.New(s.DB, s.client, s.translationKey)
	done := make(chan error, 1)
	go func() {
		raw := s.Dispatch(`{"id":1,"method":"newspaperTranslate","args":{"editionId":"cancel-edition","id":"story","token":"cancel-translation"}}`)
		var response struct {
			Error string `json:"error"`
		}
		json.Unmarshal([]byte(raw), &response)
		if response.Error == "" {
			done <- nil
		} else {
			done <- context.Canceled
		}
	}()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("provider request never started")
	}
	s.CancelNewspaper("different-token")
	select {
	case <-done:
		t.Fatal("unrelated token cancelled translation")
	default:
	}
	s.CancelNewspaper("cancel-translation")
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("cancelled translation succeeded")
		}
	case <-time.After(time.Second):
		t.Fatal("translation still runs after cancellation")
	}
	select {
	case <-started:
		t.Fatal("another provider batch started after cancellation")
	default:
	}
	calls := 0
	s.client.Transport = fixtureTransport(func(r *http.Request) (*http.Response, error) { calls++; return nil, context.Canceled })
	s.translator = translation.New(s.DB, s.client, s.translationKey)
	s.CancelNewspaper("cancel-before-registration")
	s.Dispatch(`{"id":2,"method":"newspaperTranslate","args":{"editionId":"cancel-edition","id":"story","token":"cancel-before-registration"}}`)
	if calls != 0 {
		t.Fatal("cancellation arriving before registration was lost")
	}
}
