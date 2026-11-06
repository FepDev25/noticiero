package store

import (
	"context"
	"errors"
	"mi-noticiero/internal/domain"
	"strconv"
	"strings"
	"time"
)

func (d *DB) NewspaperCandidates(ctx context.Context, selection domain.NewspaperSelection, limit int) ([]domain.NewspaperCandidate, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if e := ctx.Err(); e != nil {
		return nil, e
	}
	if limit < 1 || limit > 180 {
		limit = 180
	}
	args := []any{}
	filters := []string{}
	in := func(ids []domain.ID) string {
		marks := make([]string, len(ids))
		for i, id := range ids {
			marks[i] = "?"
			args = append(args, id)
		}
		return strings.Join(marks, ",")
	}
	if len(selection.CategoryIDs) > 0 {
		filters = append(filters, "EXISTS(SELECT 1 FROM article_categories ac WHERE ac.article_id=a.id AND ac.category_id IN("+in(selection.CategoryIDs)+"))")
	}
	if len(selection.SourceIDs) > 0 {
		filters = append(filters, "EXISTS(SELECT 1 FROM article_sources ax JOIN sources sx ON sx.id=ax.source_id WHERE ax.article_id=a.id AND json_extract(sx.data,'$.enabled')=1 AND sx.id IN("+in(selection.SourceIDs)+"))")
	}
	if len(filters) == 0 {
		filters = append(filters, "EXISTS(SELECT 1 FROM article_categories ac WHERE ac.article_id=a.id)")
	}
	query := `WITH candidates AS (SELECT a.data,a.published AS stamp,a.id AS article_id,coalesce((SELECT min(coalesce(p.rank,c.rank)) FROM article_categories ac JOIN categories c ON c.id=ac.category_id LEFT JOIN category_parents cp ON cp.category_id=c.id LEFT JOIN categories p ON p.id=cp.parent_id WHERE ac.article_id=a.id),999) AS priority FROM articles a WHERE EXISTS(SELECT 1 FROM article_sources ax JOIN sources sx ON sx.id=ax.source_id WHERE ax.article_id=a.id AND json_extract(sx.data,'$.enabled')=1) AND (` + strings.Join(filters, " OR ") + `)), balanced AS (SELECT *,row_number() OVER(PARTITION BY priority ORDER BY stamp DESC,article_id ASC) AS slot FROM candidates) SELECT data,priority FROM balanced ORDER BY slot ASC,priority ASC LIMIT ?`
	args = append(args, limit)
	rows, e := d.sql.Query(query, args...)
	if e != nil {
		return nil, e
	}
	out := []domain.NewspaperCandidate{}
	for _, row := range rows {
		if e = ctx.Err(); e != nil {
			return nil, e
		}
		a, e := decode[domain.Article](row[0])
		if e != nil {
			return nil, e
		}
		raw, e := d.one("SELECT s.data FROM sources s JOIN article_sources ax ON ax.source_id=s.id WHERE ax.article_id=? AND json_extract(s.data,'$.enabled')=1 ORDER BY s.id LIMIT 1", a.ID)
		if e != nil {
			return nil, e
		}
		source, e := decode[domain.Source](raw)
		if e != nil {
			return nil, e
		}
		_, ids, names, _, e := d.articleMeta(a.ID)
		if e != nil {
			return nil, e
		}
		rank, _ := strconv.Atoi(row[1])
		out = append(out, domain.NewspaperCandidate{Article: a, Source: source, CategoryIDs: ids, CategoryNames: names, Rank: rank})
	}
	return out, nil
}

func (d *DB) cleanEditionImages() error {
	return d.sql.Exec("DELETE FROM newspaper_images WHERE key NOT IN(SELECT image_key FROM newspaper_edition_images)")
}
func (d *DB) retainRecentEditions() error {
	if e := d.sql.Exec("DELETE FROM newspaper_editions WHERE kept=0 AND id NOT IN(SELECT id FROM newspaper_editions WHERE kept=0 ORDER BY created DESC,id DESC LIMIT 3)"); e != nil {
		return e
	}
	return d.cleanEditionImages()
}
func (d *DB) PutEdition(ctx context.Context, e domain.NewspaperEdition, images []domain.NewspaperImage) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if e.ID == "" || len(e.Items) == 0 || len(e.Items) > 36 {
		return errors.New("edición vacía o demasiado extensa")
	}
	return d.tx(ctx, func() error {
		if err := d.sql.Exec("INSERT INTO newspaper_editions(id,created,kept,data) VALUES(?,?,?,?)", e.ID, e.CreatedAt.UTC().Format(databaseTime), e.Kept, encode(e)); err != nil {
			return err
		}
		for _, img := range images {
			if err := d.sql.Exec("INSERT OR IGNORE INTO newspaper_images(key,data) VALUES(?,?)", img.Key, encode(img)); err != nil {
				return err
			}
		}
		for _, item := range e.Items {
			if item.ImageKey != "" {
				if err := d.sql.Exec("INSERT OR IGNORE INTO newspaper_edition_images(edition_id,image_key) VALUES(?,?)", e.ID, item.ImageKey); err != nil {
					return err
				}
			}
		}
		return d.retainRecentEditions()
	})
}
func (d *DB) getEdition(id domain.ID) (domain.NewspaperEdition, error) {
	rows, e := d.sql.Query("SELECT data,kept FROM newspaper_editions WHERE id=?", id)
	if e != nil {
		return domain.NewspaperEdition{}, e
	}
	if len(rows) == 0 {
		return domain.NewspaperEdition{}, errors.New("edición no encontrada")
	}
	out, e := decode[domain.NewspaperEdition](rows[0][0])
	out.Kept = rows[0][1] == "1"
	return out, e
}
func (d *DB) GetEdition(ctx context.Context, id domain.ID) (domain.NewspaperEdition, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if e := ctx.Err(); e != nil {
		return domain.NewspaperEdition{}, e
	}
	return d.getEdition(id)
}
func (d *DB) ListEditions(ctx context.Context) ([]domain.NewspaperSummary, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if e := ctx.Err(); e != nil {
		return nil, e
	}
	rows, e := d.sql.Query("SELECT id,json_extract(data,'$.title'),created,kept,json_array_length(json_extract(data,'$.items')) FROM newspaper_editions ORDER BY created DESC,id DESC")
	if e != nil {
		return nil, e
	}
	out := []domain.NewspaperSummary{}
	for _, r := range rows {
		created, e := time.Parse(databaseTime, r[2])
		if e != nil {
			return nil, e
		}
		count, _ := strconv.Atoi(r[4])
		out = append(out, domain.NewspaperSummary{ID: domain.ID(r[0]), Title: r[1], CreatedAt: created, Kept: r[3] == "1", Count: count})
	}
	return out, nil
}
func (d *DB) KeepEdition(ctx context.Context, id domain.ID, keep bool) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.tx(ctx, func() error {
		if _, e := d.getEdition(id); e != nil {
			return e
		}
		if e := d.sql.Exec("UPDATE newspaper_editions SET kept=? WHERE id=?", keep, id); e != nil {
			return e
		}
		if !keep {
			return d.retainRecentEditions()
		}
		return nil
	})
}
func (d *DB) DeleteEdition(ctx context.Context, id domain.ID) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.tx(ctx, func() error {
		if e := d.sql.Exec("DELETE FROM newspaper_editions WHERE id=?", id); e != nil {
			return e
		}
		return d.cleanEditionImages()
	})
}
func (d *DB) EditionImage(ctx context.Context, id domain.ID, key string) (domain.NewspaperImage, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if e := ctx.Err(); e != nil {
		return domain.NewspaperImage{}, e
	}
	raw, e := d.one("SELECT i.data FROM newspaper_images i JOIN newspaper_edition_images ei ON ei.image_key=i.key WHERE ei.edition_id=? AND i.key=?", id, key)
	if e != nil {
		return domain.NewspaperImage{}, e
	}
	return decode[domain.NewspaperImage](raw)
}
func (d *DB) SaveEditionArticle(ctx context.Context, editionID, articleID domain.ID) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.tx(ctx, func() error {
		edition, e := d.getEdition(editionID)
		if e != nil {
			return e
		}
		for _, item := range edition.Items {
			if item.Article.ID == articleID {
				saved := domain.SavedArticle{Article: item.Article, SourceName: item.SourceName, CategoryNames: []string{item.Section}, SavedAt: time.Now().UTC()}
				return d.sql.Exec("INSERT OR IGNORE INTO saved(article_id,data,search_text) VALUES(?,?,?)", articleID, encode(saved), domain.Fold(item.Article.Title+" "+item.Article.Excerpt+" "+item.SourceName))
			}
		}
		return errors.New("noticia no incluida en esta edición")
	})
}
