package store

import (
	"context"
	"mi-noticiero/internal/domain"
)

type SelectionDefaults struct {
	Version        string              `json:"version"`
	Assignments    []domain.Assignment `json:"assignments"`
	DisableSources []domain.ID         `json:"disableSources"`
}

// InstallSelectionDefaults changes only untouched initial rules, once per version.
// Missing assignments are added only when this source still has an untouched
// default assignment. This avoids restoring removed sources/categories.
func (d *DB) InstallSelectionDefaults(ctx context.Context, defaults SelectionDefaults) error {
	if defaults.Version == "" {
		return nil
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.tx(ctx, func() error {
		versions, err := d.sql.Query("SELECT value FROM metadata WHERE key='selection_defaults'")
		if err != nil {
			return err
		}
		if len(versions) > 0 && versions[0][0] == defaults.Version {
			return nil
		}
		current, err := d.assignments()
		if err != nil {
			return err
		}
		type key struct{ source, category domain.ID }
		existing := map[key]domain.Assignment{}
		untouched := map[domain.ID]bool{}
		for _, a := range current {
			existing[key{a.SourceID, a.CategoryID}] = a
		}
		for _, a := range defaults.Assignments {
			if old, ok := existing[key{a.SourceID, a.CategoryID}]; ok && old.Rule.Empty() {
				untouched[a.SourceID] = true
			}
		}
		for _, a := range defaults.Assignments {
			old, exists := existing[key{a.SourceID, a.CategoryID}]
			if (exists && !old.Rule.Empty()) || (!exists && !untouched[a.SourceID]) {
				continue
			}
			targets, err := d.sql.Query("SELECT 1 FROM sources s JOIN categories c ON c.id=? WHERE s.id=?", a.CategoryID, a.SourceID)
			if err != nil {
				return err
			}
			if len(targets) == 0 {
				continue
			}
			if err := d.sql.Exec("INSERT OR REPLACE INTO assignments(source_id,category_id,rule) VALUES(?,?,?)", a.SourceID, a.CategoryID, encode(a.Rule)); err != nil {
				return err
			}
			// Old cached articles predate publisher topics. Request a full feed on
			// the next scheduled attempt, preserving Retry-After/backoff status.
			if len(a.Rule.Topics)+len(a.Rule.ExcludeTopics) > 0 {
				if err := d.sql.Exec("UPDATE source_state SET validators='{}' WHERE source_id=?", a.SourceID); err != nil {
					return err
				}
			}
		}
		for _, id := range defaults.DisableSources {
			rows, err := d.sql.Query("SELECT data FROM sources WHERE id=?", id)
			if err != nil {
				return err
			}
			if len(rows) == 0 {
				continue
			}
			source, err := decode[domain.Source](rows[0][0])
			if err != nil {
				return err
			}
			source.Enabled = false
			if err = d.sql.Exec("UPDATE sources SET data=? WHERE id=?", encode(source), id); err != nil {
				return err
			}
		}
		if err = d.reclassify(); err != nil {
			return err
		}
		return d.sql.Exec("INSERT OR REPLACE INTO metadata(key,value) VALUES('selection_defaults',?)", defaults.Version)
	})
}
