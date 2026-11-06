package store

import (
	"context"
	"errors"
	"mi-noticiero/internal/domain"
	"strconv"
	"time"
)

const TranslationMonthlyLimit = 500000

func (d *DB) GetTranslation(ctx context.Context, hash string) (domain.Translation, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	s, e := d.one("SELECT data FROM translation_cache WHERE hash=?", hash)
	if e != nil {
		return domain.Translation{}, e
	}
	return decode[domain.Translation](s)
}
func (d *DB) PutTranslation(ctx context.Context, t domain.Translation) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.tx(ctx, func() error {
		if e := d.sql.Exec("INSERT INTO translation_cache(hash,data,created) VALUES(?,?,?) ON CONFLICT(hash) DO UPDATE SET data=excluded.data,created=excluded.created", t.Hash, encode(t), t.CreatedAt.UTC().Format(databaseTime)); e != nil {
			return e
		}
		return d.sql.Exec("DELETE FROM translation_cache WHERE hash NOT IN(SELECT hash FROM translation_cache ORDER BY created DESC,hash LIMIT 1000)")
	})
}
func (d *DB) translationUsage(now time.Time) (domain.TranslationUsage, error) {
	u := domain.TranslationUsage{Month: now.UTC().Format("2006-01"), Limit: TranslationMonthlyLimit}
	rows, e := d.sql.Query("SELECT characters FROM translation_usage WHERE month=?", u.Month)
	if e != nil {
		return u, e
	}
	if len(rows) > 0 {
		u.Used, e = strconv.Atoi(rows[0][0])
	}
	return u, e
}
func (d *DB) TranslationUsage(ctx context.Context, now time.Time) (domain.TranslationUsage, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.translationUsage(now)
}
func (d *DB) ReserveTranslation(ctx context.Context, now time.Time, characters int) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.tx(ctx, func() error {
		u, e := d.translationUsage(now)
		if e != nil {
			return e
		}
		if characters < 1 || characters > u.Limit-u.Used {
			return errors.New("límite mensual local de traducción alcanzado (500.000 caracteres)")
		}
		return d.sql.Exec("INSERT INTO translation_usage(month,characters) VALUES(?,?) ON CONFLICT(month) DO UPDATE SET characters=characters+excluded.characters", u.Month, characters)
	})
}
