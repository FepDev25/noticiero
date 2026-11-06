package store

import (
	"context"
	"mi-noticiero/internal/domain"
	"path/filepath"
	"testing"
	"time"
)

func TestSourceURLChangeClearsValidatorsAndStatus(t *testing.T) {
	for _, changed := range []bool{false, true} {
		t.Run(map[bool]string{false: "same URL", true: "new URL"}[changed], func(t *testing.T) {
			db, err := Open(filepath.Join(t.TempDir(), "n.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			ctx := context.Background()
			s := domain.Source{ID: "s", PublisherID: "p", URL: "https://example.com/old", Kind: "feed", Enabled: true}
			if err = db.PutSource(ctx, s); err != nil {
				t.Fatal(err)
			}
			if err = db.Ingest(ctx, s, domain.FetchResult{CheckedAt: time.Now(), Validators: domain.Validators{ETag: "old-tag"}}); err != nil {
				t.Fatal(err)
			}
			s.Name = "Renamed"
			s.Enabled = false
			if changed {
				s.URL = "https://example.com/new"
			}
			if err = db.PutSource(ctx, s); err != nil {
				t.Fatal(err)
			}
			validators, err := db.GetValidators(ctx, s.ID)
			if err != nil {
				t.Fatal(err)
			}
			statuses, err := db.GetStatuses(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if changed {
				if validators.ETag != "" || len(statuses) != 0 {
					t.Fatalf("old response state retained: %+v %+v", validators, statuses)
				}
			} else if validators.ETag != "old-tag" || len(statuses) != 1 {
				t.Fatalf("same-URL edit erased response state: %+v %+v", validators, statuses)
			}
		})
	}
}
