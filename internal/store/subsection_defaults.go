package store

import (
	"context"
	"mi-noticiero/internal/domain"
)

func (d *DB) InstallSubsections(ctx context.Context, b domain.SubsectionDefaults) error {
	if b.Version == "" {
		return nil
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.tx(ctx, func() error {
		rows, e := d.sql.Query("SELECT value FROM metadata WHERE key=?", "subsections:"+b.Version)
		if e != nil {
			return e
		}
		if len(rows) > 0 {
			return nil
		}
		cats, e := d.categories()
		if e != nil {
			return e
		}
		ids := map[domain.ID]domain.ID{}
		byID := map[domain.ID]domain.Category{}
		rank := 0
		for _, c := range cats {
			ids[c.ID] = c.ID
			byID[c.ID] = c
			if c.Rank >= rank {
				rank = c.Rank + 1
			}
		}
		roles, e := d.sql.Query("SELECT role,category_id FROM feature_categories")
		if e != nil {
			return e
		}
		for _, r := range roles {
			ids[domain.ID(r[0])] = domain.ID(r[1])
		}
		for key, name := range b.ParentNames {
			if ids[key] != "" {
				continue
			}
			for _, c := range cats {
				if domain.Fold(c.Name) == domain.Fold(name) {
					ids[key] = c.ID
					break
				}
			}
		}
		for _, link := range b.Links {
			child, parent := ids[link.ID], ids[link.ParentID]
			if child == "" || parent == "" {
				continue
			}
			c := byID[child]
			if byID[parent].ParentID != "" || c.ParentID != "" {
				continue
			}
			c.ParentID = parent
			if e = d.putCategory(c); e != nil {
				return e
			}
			byID[c.ID] = c
		}
		enabledChildren := map[domain.ID]bool{}
		for _, def := range b.Categories {
			parent := ids[def.ParentID]
			if parent == "" || byID[parent].ParentID != "" {
				continue
			}
			id := ids[def.ID]
			if id == "" {
				for _, c := range cats {
					if domain.Fold(c.Name) == domain.Fold(def.Name) {
						id = c.ID
						break
					}
				}
			}
			c, exists := byID[id]
			if !exists {
				c = domain.Category{ID: domain.NewID(), Name: def.Name, Rank: rank, ParentID: parent}
				rank++
			} else if c.ParentID == "" {
				c.ParentID = parent
			}
			if e = d.putCategory(c); e != nil {
				return e
			}
			ids[def.ID] = c.ID
			byID[c.ID] = c
			enabledChildren[def.ID] = true
		}
		needed := map[domain.ID]bool{}
		for _, a := range b.Assignments {
			if enabledChildren[a.CategoryID] {
				needed[a.SourceID] = true
			}
		}
		current, e := d.sources()
		if e != nil {
			return e
		}
		sourceIDs := map[domain.ID]domain.ID{}
		for _, s := range current {
			sourceIDs[s.ID] = s.ID
		}
		for _, candidate := range b.Sources {
			if !needed[candidate.ID] {
				continue
			}
			canonical, e := domain.CanonicalURL(candidate.URL)
			if e != nil {
				return e
			}
			original := candidate.ID
			id := domain.ID("")
			for _, old := range current {
				u, e := domain.CanonicalURL(old.URL)
				if e != nil {
					return e
				}
				if u == canonical {
					id = old.ID
					break
				}
			}
			if id == "" {
				id = candidate.ID
				if sourceIDs[id] != "" {
					id = domain.NewID()
				}
				candidate.ID = id
				candidate.Categories = append([]domain.ID(nil), candidate.Categories...)
				for i, key := range candidate.Categories {
					candidate.Categories[i] = ids[key]
				}
				if e = d.sql.Exec("INSERT INTO sources(id,data) VALUES(?,?)", id, encode(candidate)); e != nil {
					return e
				}
				current = append(current, candidate)
			}
			sourceIDs[original] = id
		}
		for _, a := range b.Assignments {
			if !enabledChildren[a.CategoryID] {
				continue
			}
			source, category := sourceIDs[a.SourceID], ids[a.CategoryID]
			if source == "" {
				continue
			} // A user may have removed an old base source.
			if e = d.sql.Exec("INSERT OR IGNORE INTO assignments(source_id,category_id,rule) VALUES(?,?,?)", source, category, encode(a.Rule)); e != nil {
				return e
			}
		}
		if e = d.reclassify(); e != nil {
			return e
		}
		return d.sql.Exec("INSERT INTO metadata(key,value) VALUES(?,?)", "subsections:"+b.Version, "1")
	})
}
