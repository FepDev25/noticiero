package store

import (
	"context"
	"errors"
	"mi-noticiero/internal/domain"
)

func (d *DB) ensureRole(role string) (domain.ID, error) {
	rows, e := d.sql.Query("SELECT category_id FROM feature_categories WHERE role=?", role)
	if e != nil {
		return "", e
	}
	if len(rows) > 0 {
		return domain.ID(rows[0][0]), nil
	}
	name := "Juegos"
	if role == "mmos" {
		name = "MMOs"
	} else if role != "games" {
		return "", errors.New("sección inválida")
	}
	cats, e := d.categories()
	if e != nil {
		return "", e
	}
	id := domain.NewID()
	rank := 0
	for _, c := range cats {
		if domain.Fold(c.Name) == domain.Fold(name) {
			id = c.ID
		}
		if c.Rank >= rank {
			rank = c.Rank + 1
		}
	}
	found := false
	for _, c := range cats {
		if c.ID == id {
			found = true
		}
	}
	if !found {
		if e = d.sql.Exec("INSERT INTO categories(id,name,rank) VALUES(?,?,?)", id, name, rank); e != nil {
			return "", e
		}
	}
	return id, d.sql.Exec("INSERT INTO feature_categories(role,category_id) VALUES(?,?)", role, id)
}
func (d *DB) assignFollowSources(f domain.Follow) error {
	category, e := d.ensureRole(f.Scope)
	if e != nil {
		return e
	}
	for _, m := range f.Matchers {
		rows, e := d.sql.Query("SELECT 1 FROM assignments WHERE source_id=? AND category_id=?", m.SourceID, category)
		if e != nil {
			return e
		}
		if len(rows) > 0 {
			continue
		}
		if e = d.sql.Exec("INSERT INTO assignments(source_id,category_id,rule) VALUES(?,?,?)", m.SourceID, category, encode(domain.Rule{})); e != nil {
			return e
		}
		if e = d.sql.Exec("INSERT OR IGNORE INTO follow_assignments(source_id,category_id) VALUES(?,?)", m.SourceID, category); e != nil {
			return e
		}
	}
	return nil
}

// InstallFeature maps identities once and commits the marker only after all rows succeed.
func (d *DB) InstallFeature(ctx context.Context, b domain.FeatureBundle) error {
	if b.Version == "" {
		return nil
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.tx(ctx, func() error {
		rows, e := d.sql.Query("SELECT value FROM metadata WHERE key=?", "feature:"+b.Version)
		if e != nil {
			return e
		}
		if len(rows) > 0 {
			return nil
		}
		categoryIDs := map[domain.ID]domain.ID{}
		for _, c := range b.Categories {
			id, e := d.ensureRole(string(c.ID))
			if e != nil {
				return e
			}
			categoryIDs[c.ID] = id
		}
		current, e := d.sources()
		if e != nil {
			return e
		}
		sourceIDs := map[domain.ID]domain.ID{}
		for _, source := range b.Sources {
			originalID := source.ID
			canonical, e := domain.CanonicalURL(source.URL)
			if e != nil {
				return e
			}
			id := source.ID
			reuse := false
			for _, old := range current {
				u, e := domain.CanonicalURL(old.URL)
				if e != nil {
					return e
				}
				if u == canonical {
					id = old.ID
					reuse = true
					// Add internal routing metadata, preserving editable preferences.
					if old.FollowScope == "" {
						old.FollowScope = source.FollowScope
					}
					old.Discovery = old.Discovery || source.Discovery
					if e = d.sql.Exec("UPDATE sources SET data=? WHERE id=?", encode(old), old.ID); e != nil {
						return e
					}
					break
				}
			}
			if !reuse {
				for _, old := range current {
					if old.ID == id {
						id = domain.NewID()
						break
					}
				}
				source.ID = id
				source.Categories = append([]domain.ID(nil), source.Categories...)
				for i, cid := range source.Categories {
					if mapped, ok := categoryIDs[cid]; ok {
						source.Categories[i] = mapped
					}
				}
				if e = d.sql.Exec("INSERT INTO sources(id,data) VALUES(?,?)", id, encode(source)); e != nil {
					return e
				}
				current = append(current, source)
			}
			sourceIDs[originalID] = id
		}
		for _, a := range b.Assignments {
			sid, ok := sourceIDs[a.SourceID]
			if !ok {
				return errors.New("fuente de catálogo sin mapear")
			}
			cid, ok := categoryIDs[a.CategoryID]
			if !ok {
				return errors.New("categoría de catálogo sin mapear")
			}
			rows, e := d.sql.Query("SELECT 1 FROM assignments WHERE source_id=? AND category_id=?", sid, cid)
			if e != nil {
				return e
			}
			if len(rows) > 0 {
				continue
			}
			if e = d.sql.Exec("INSERT INTO assignments(source_id,category_id,rule) VALUES(?,?,?)", sid, cid, encode(a.Rule)); e != nil {
				return e
			}
			if e = d.sql.Exec("INSERT OR IGNORE INTO follow_assignments(source_id,category_id) VALUES(?,?)", sid, cid); e != nil {
				return e
			}
		}
		existing, e := d.follows()
		if e != nil {
			return e
		}
		for _, f := range b.Follows {
			reuse := false
			for _, old := range existing {
				if old.ID == f.ID || (old.Scope == f.Scope && domain.Fold(old.Name) == domain.Fold(f.Name)) {
					reuse = true
					break
				}
			}
			if reuse {
				continue
			}
			f.Matchers = append([]domain.FollowMatcher(nil), f.Matchers...)
			for i, m := range f.Matchers {
				id, ok := sourceIDs[m.SourceID]
				if !ok {
					return errors.New("fuente de seguimiento sin mapear")
				}
				f.Matchers[i].SourceID = id
			}
			if e = d.putFollow(f); e != nil {
				return e
			}
		}
		// Reindex only the sort column; the article and saved JSON copies remain intact.
		articles, e := d.sql.Query("SELECT data FROM articles")
		if e != nil {
			return e
		}
		for _, r := range articles {
			a, e := decode[domain.Article](r[0])
			if e != nil {
				return e
			}
			if e = d.sql.Exec("UPDATE articles SET published=? WHERE id=?", domain.EffectiveTime(a).UTC().Format(databaseTime), a.ID); e != nil {
				return e
			}
		}
		if e = d.reclassify(); e != nil {
			return e
		}
		return d.sql.Exec("INSERT INTO metadata(key,value) VALUES(?,?)", "feature:"+b.Version, "1")
	})
}
