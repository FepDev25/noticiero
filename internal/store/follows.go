package store

import (
	"context"
	"errors"
	"mi-noticiero/internal/domain"
	"strings"
)

func (d *DB) follows() ([]domain.Follow, error) {
	rows, e := d.sql.Query("SELECT data FROM follows ORDER BY json_extract(data,'$.name'),id")
	out := []domain.Follow{}
	for _, r := range rows {
		f, err := decode[domain.Follow](r[0])
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, e
}
func (d *DB) ListFollows(ctx context.Context) ([]domain.Follow, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.follows()
}
func (d *DB) putFollow(f domain.Follow) error {
	if e := domain.ValidateFollow(f); e != nil {
		return e
	}
	f.Name = strings.TrimSpace(f.Name)
	all, e := d.follows()
	if e != nil {
		return e
	}
	for _, other := range all {
		if other.ID != f.ID && other.Scope == f.Scope && domain.Fold(other.Name) == domain.Fold(f.Name) {
			return errors.New("ya existe un seguimiento con ese nombre")
		}
	}
	for _, m := range f.Matchers {
		rows, e := d.sql.Query("SELECT id FROM sources WHERE id=?", m.SourceID)
		if e != nil {
			return e
		}
		if len(rows) == 0 {
			return errors.New("fuente de seguimiento inexistente")
		}
	}
	if e = d.assignFollowSources(f); e != nil {
		return e
	}
	return d.sql.Exec("INSERT INTO follows(id,data) VALUES(?,?) ON CONFLICT(id) DO UPDATE SET data=excluded.data", f.ID, encode(f))
}
func (d *DB) PutFollow(ctx context.Context, f domain.Follow) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.tx(ctx, func() error {
		if e := d.putFollow(f); e != nil {
			return e
		}
		return d.reclassify()
	})
}
func (d *DB) DeleteFollow(ctx context.Context, id domain.ID) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.tx(ctx, func() error {
		if e := d.sql.Exec("DELETE FROM follows WHERE id=?", id); e != nil {
			return e
		}
		return d.reclassify()
	})
}
func (d *DB) FeatureCategories(ctx context.Context) (map[string]domain.ID, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	rows, e := d.sql.Query("SELECT role,category_id FROM feature_categories")
	out := map[string]domain.ID{}
	for _, r := range rows {
		out[r[0]] = domain.ID(r[1])
	}
	return out, e
}

type followState struct {
	active, any map[string]bool
	sources     map[domain.ID]domain.Source
}

func (d *DB) classifyFollows(a domain.Article) (followState, error) {
	state := followState{map[string]bool{}, map[string]bool{}, map[domain.ID]domain.Source{}}
	if e := d.sql.Exec("DELETE FROM article_follows WHERE article_id=?", a.ID); e != nil {
		return state, e
	}
	if e := d.sql.Exec("DELETE FROM article_discovery WHERE article_id=?", a.ID); e != nil {
		return state, e
	}
	rows, e := d.sql.Query("SELECT s.data FROM sources s JOIN article_sources x ON x.source_id=s.id WHERE x.article_id=? AND json_extract(s.data,'$.enabled')=1", a.ID)
	if e != nil {
		return state, e
	}
	for _, r := range rows {
		s, err := decode[domain.Source](r[0])
		if err != nil {
			return state, err
		}
		state.sources[s.ID] = s
	}
	follows, e := d.follows()
	if e != nil {
		return state, e
	}
	for _, f := range follows {
		for _, m := range f.Matchers {
			if _, ok := state.sources[m.SourceID]; ok && domain.MatchArticle(m.Rule, a) {
				state.any[f.Scope] = true
				if f.Enabled {
					state.active[f.Scope] = true
				}
				if e = d.sql.Exec("INSERT OR IGNORE INTO article_follows(article_id,follow_id) VALUES(?,?)", a.ID, f.ID); e != nil {
					return state, e
				}
				break
			}
		}
	}
	return state, nil
}
func (d *DB) followMeta(id domain.ID) ([]domain.ID, []string, error) {
	rows, e := d.sql.Query("SELECT f.id,f.data FROM follows f JOIN article_follows af ON af.follow_id=f.id WHERE af.article_id=? AND json_extract(f.data,'$.enabled')=1 ORDER BY json_extract(f.data,'$.name')", id)
	ids := []domain.ID{}
	names := []string{}
	for _, r := range rows {
		f, err := decode[domain.Follow](r[1])
		if err != nil {
			return nil, nil, err
		}
		ids = append(ids, f.ID)
		names = append(names, f.Name)
	}
	return ids, names, e
}
