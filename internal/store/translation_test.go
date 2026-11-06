package store

import (
	"context"
	"mi-noticiero/internal/domain"
	"testing"
	"time"
)

func TestTranslationCacheAndQuotaPersistWithoutMutatingNews(t *testing.T) {
	db, path := testDB(t)
	ctx := context.Background()
	now := time.Now().UTC()
	if e := db.ReserveTranslation(ctx, now, 400000); e != nil {
		t.Fatal(e)
	}
	if e := db.ReserveTranslation(ctx, now, 100001); e == nil {
		t.Fatal("monthly cap exceeded")
	}
	v := domain.Translation{Hash: "hash", Title: "Título", BodyHTML: "<p>Texto</p>", CreatedAt: now}
	if e := db.PutTranslation(ctx, v); e != nil {
		t.Fatal(e)
	}
	other, e := Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer other.Close()
	got, e := other.GetTranslation(ctx, "hash")
	if e != nil || got.Title != v.Title {
		t.Fatal("cache missing", e)
	}
	usage, e := other.TranslationUsage(ctx, now)
	if e != nil || usage.Used != 400000 || usage.Limit != 500000 {
		t.Fatal(usage, e)
	}
	usage, _ = other.TranslationUsage(ctx, now.AddDate(0, 1, 0))
	if usage.Used != 0 {
		t.Fatal("month not reset")
	}
}
