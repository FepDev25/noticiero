package store

import (
	"context"
	"mi-noticiero/internal/domain"
	"strconv"
	"time"
)

func (d *DB) get(id domain.ID) (domain.Article, error) {
	v, e := d.one("SELECT data FROM articles WHERE id=?", id)
	if e != nil {
		return domain.Article{}, e
	}
	return decode[domain.Article](v)
}
func (d *DB) GetArticle(ctx context.Context, id domain.ID) (domain.Article, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.get(id)
}

const databaseTime = "2006-01-02T15:04:05.000000000Z"

func (d *DB) write(a domain.Article, sourceName string) error {
	published := domain.EffectiveTime(a)
	return d.sql.Exec("INSERT INTO articles(id,publisher_id,url,data,seen,published,search_text) VALUES(?,?,?,?,?,?,?) ON CONFLICT(id) DO UPDATE SET url=excluded.url,data=excluded.data,published=excluded.published,search_text=excluded.search_text", a.ID, a.PublisherID, a.URL, encode(a), a.FirstSeenAt.UTC().Format(databaseTime), published.UTC().Format(databaseTime), domain.Fold(a.Title+" "+a.Excerpt+" "+sourceName))
}
func (d *DB) Ingest(ctx context.Context, s domain.Source, r domain.FetchResult) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.tx(ctx, func() error {
		status := domain.SourceStatus{SourceID: s.ID, LastAttemptAt: &r.CheckedAt, LastSuccessAt: &r.CheckedAt}
		if old, e := d.one("SELECT status FROM source_state WHERE source_id=?", s.ID); e == nil {
			v, _ := decode[domain.SourceStatus](old)
			status.LatestPublishedAt = v.LatestPublishedAt
			status.LatestUpdatedAt = v.LatestUpdatedAt
		}
		for _, e := range r.Entries {
			a := e.Article
			u, err := domain.CanonicalURL(a.URL)
			if err != nil {
				return err
			}
			a.URL = u
			a.PublisherID = s.PublisherID
			if a.FirstSeenAt.IsZero() {
				a.FirstSeenAt = r.CheckedAt
			}
			id := ""
			if e.ExternalID != "" {
				id, _ = d.one("SELECT article_id FROM aliases WHERE source_id=? AND external_id=?", s.ID, e.ExternalID)
			}
			if id == "" {
				id, _ = d.one("SELECT article_id FROM article_urls WHERE publisher_id=? AND url=?", s.PublisherID, a.URL)
			}
			if id != "" {
				old, err := d.get(domain.ID(id))
				if err != nil {
					return err
				}
				a.ID = old.ID
				a.FirstSeenAt = old.FirstSeenAt
				if a.BodyHTML == "" && old.BodyHTML != "" {
					a.BodyHTML = old.BodyHTML
					a.ContentKind = "body"
				}
			} else {
				a.ID = domain.NewID()
			}
			if a.ModifiedAt != nil && (status.LatestUpdatedAt == nil || a.ModifiedAt.After(*status.LatestUpdatedAt)) {
				status.LatestUpdatedAt = a.ModifiedAt
			}
			if a.PublishedAt != nil && (status.LatestPublishedAt == nil || a.PublishedAt.After(*status.LatestPublishedAt)) {
				status.LatestPublishedAt = a.PublishedAt
			}
			// Old publisher history must not re-enter the rolling cache after pruning.
			// Keep source dates above, and permit enrichment of explicitly saved articles.
			if domain.EffectiveTime(a).Before(r.CheckedAt.Add(-30 * 24 * time.Hour)) {
				if _, err := d.one("SELECT article_id FROM saved WHERE article_id=?", a.ID); err != nil {
					continue
				}
			}
			if err = d.write(a, s.Name); err != nil {
				return err
			}
			if err = d.sql.Exec("INSERT OR IGNORE INTO article_urls(publisher_id,url,article_id) VALUES(?,?,?)", s.PublisherID, a.URL, a.ID); err != nil {
				return err
			}
			if e.ExternalID != "" {
				if err = d.sql.Exec("INSERT OR REPLACE INTO aliases(source_id,external_id,article_id) VALUES(?,?,?)", s.ID, e.ExternalID, a.ID); err != nil {
					return err
				}
			}
			if err = d.sql.Exec("INSERT OR IGNORE INTO article_sources(article_id,source_id) VALUES(?,?)", a.ID, s.ID); err != nil {
				return err
			}
			if err = d.classify(a); err != nil {
				return err
			}
			if err = d.enrich(a); err != nil {
				return err
			}

		}
		return d.sql.Exec("INSERT INTO source_state(source_id,status,validators) VALUES(?,?,?) ON CONFLICT(source_id) DO UPDATE SET status=excluded.status,validators=excluded.validators", s.ID, encode(status), encode(r.Validators))
	})
}
func (d *DB) articleMeta(id domain.ID) (string, []domain.ID, []string, int, error) {
	rows, e := d.sql.Query("SELECT s.data FROM article_sources a JOIN sources s ON s.id=a.source_id WHERE a.article_id=? ORDER BY s.id LIMIT 1", id)
	name := ""
	if len(rows) > 0 {
		s, _ := decode[domain.Source](rows[0][0])
		name = s.Name
	}
	cats, e2 := d.sql.Query("SELECT c.id,c.name,c.rank FROM article_categories a JOIN categories c ON c.id=a.category_id WHERE a.article_id=? ORDER BY c.rank,c.id", id)
	if e == nil {
		e = e2
	}
	ids := []domain.ID{}
	names := []string{}
	rank := 999
	for i, r := range cats {
		ids = append(ids, domain.ID(r[0]))
		names = append(names, r[1])
		if i == 0 {
			rank, _ = strconv.Atoi(r[2])
		}
	}
	return name, ids, names, rank, e
}
func (d *DB) SetContent(ctx context.Context, id domain.ID, body string, kind domain.ContentKind) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.tx(ctx, func() error {
		a, e := d.get(id)
		if e != nil {
			return e
		}
		a.BodyHTML = body
		a.ContentKind = kind
		name, _, _, _, _ := d.articleMeta(id)
		if e = d.write(a, name); e != nil {
			return e
		}
		return d.enrich(a)
	})
}
func (d *DB) ArticleSource(ctx context.Context, id domain.ID) (domain.Source, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	v, e := d.one("SELECT s.data FROM sources s JOIN article_sources a ON s.id=a.source_id WHERE a.article_id=? ORDER BY s.id LIMIT 1", id)
	if e != nil {
		return domain.Source{}, e
	}
	return decode[domain.Source](v)
}
