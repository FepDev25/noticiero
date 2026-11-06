package store

import (
	"context"
	"mi-noticiero/internal/domain"
	"time"
)

func (d *DB) SaveArticle(ctx context.Context, id domain.ID) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if _, e := d.one("SELECT article_id FROM saved WHERE article_id=?", id); e == nil {
		return nil
	}
	a, e := d.get(id)
	if e != nil {
		return e
	}
	name, _, cats, _, e := d.articleMeta(id)
	if e != nil {
		return e
	}
	_, followNames, e := d.followMeta(id)
	if e != nil {
		return e
	}
	snapshot := domain.SavedArticle{FollowNames: followNames, Article: a, SourceName: name, CategoryNames: cats, SavedAt: time.Now().UTC()}
	return d.sql.Exec("INSERT INTO saved(article_id,data,search_text) VALUES(?,?,?)", id, encode(snapshot), domain.Fold(a.Title+" "+a.Excerpt+" "+name))
}
func (d *DB) UnsaveArticle(ctx context.Context, id domain.ID) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.sql.Exec("DELETE FROM saved WHERE article_id=?", id)
}
func (d *DB) GetSavedArticle(ctx context.Context, id domain.ID) (domain.SavedArticle, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	v, e := d.one("SELECT data FROM saved WHERE article_id=?", id)
	if e != nil {
		return domain.SavedArticle{}, e
	}
	return decode[domain.SavedArticle](v)
}
func (d *DB) enrich(a domain.Article) error {
	if a.BodyHTML == "" {
		return nil
	}
	v, e := d.one("SELECT data FROM saved WHERE article_id=?", a.ID)
	if e != nil {
		return nil
	}
	s, e := decode[domain.SavedArticle](v)
	if e != nil {
		return e
	}
	if s.Article.BodyHTML != "" {
		return nil
	}
	s.Article.BodyHTML = a.BodyHTML
	s.Article.ContentKind = "body"
	return d.sql.Exec("UPDATE saved SET data=? WHERE article_id=?", encode(s), a.ID)
}
func (d *DB) Prune(ctx context.Context, now time.Time) (int, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	rows, e := d.sql.Query("SELECT id FROM articles WHERE published < ? AND id NOT IN(SELECT article_id FROM saved)", now.Add(-30*24*time.Hour).UTC().Format(databaseTime))
	if e != nil {
		return 0, e
	}
	e = d.tx(ctx, func() error {
		for _, r := range rows {
			if e := d.sql.Exec("DELETE FROM articles WHERE id=?", r[0]); e != nil {
				return e
			}
		}
		return nil
	})
	return len(rows), e
}
