package store

import (
	"context"
	"errors"
	"mi-noticiero/internal/domain"
	"strconv"
	"strings"
)

func (d *DB) categories() ([]domain.Category, error) {
	rows, e := d.sql.Query("SELECT c.id,c.name,c.rank,coalesce(p.parent_id,'') FROM categories c LEFT JOIN category_parents p ON p.category_id=c.id ORDER BY c.rank,c.id")
	out := []domain.Category{}
	for _, r := range rows {
		n, _ := strconv.Atoi(r[2])
		out = append(out, domain.Category{ID: domain.ID(r[0]), Name: r[1], Rank: n, ParentID: domain.ID(r[3])})
	}
	return out, e
}
func (d *DB) ListCategories(ctx context.Context) ([]domain.Category, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.categories()
}
func (d *DB) PutCategory(ctx context.Context, c domain.Category) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.tx(ctx, func() error { return d.putCategory(c) })
}
func (d *DB) putCategory(c domain.Category) error {
	c.Name = strings.TrimSpace(c.Name)
	if c.Name == "" || len(c.Name) > 100 {
		return errors.New("nombre de categoría inválido")
	}
	all, e := d.categories()
	if e != nil {
		return e
	}
	for _, other := range all {
		if other.ID != c.ID && domain.Fold(other.Name) == domain.Fold(c.Name) {
			return errors.New("ya existe una categoría con ese nombre")
		}
	}
	if c.ParentID != "" {
		if c.ID == c.ParentID {
			return errors.New("una categoría no puede ser su propia sección principal")
		}
		found := false
		for _, other := range all {
			if other.ID == c.ParentID {
				found = true
				if other.ParentID != "" {
					return errors.New("elige una categoría principal, no otra subsección")
				}
			}
			if other.ParentID == c.ID {
				return errors.New("una categoría con subsecciones debe mantenerse en el nivel principal")
			}
		}
		if !found {
			return errors.New("categoría principal no encontrada")
		}
	}
	if e := d.sql.Exec("INSERT INTO categories(id,name,rank) VALUES(?,?,?) ON CONFLICT(id) DO UPDATE SET name=excluded.name,rank=excluded.rank", c.ID, c.Name, c.Rank); e != nil {
		return e
	}
	if c.ParentID == "" {
		return d.sql.Exec("DELETE FROM category_parents WHERE category_id=?", c.ID)
	}
	return d.sql.Exec("INSERT INTO category_parents(category_id,parent_id) VALUES(?,?) ON CONFLICT(category_id) DO UPDATE SET parent_id=excluded.parent_id", c.ID, c.ParentID)
}
func (d *DB) DeleteCategory(ctx context.Context, id domain.ID) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.sql.Exec("DELETE FROM categories WHERE id=?", id)
}
func (d *DB) sources() ([]domain.Source, error) {
	rows, e := d.sql.Query("SELECT data FROM sources ORDER BY id")
	out := []domain.Source{}
	for _, r := range rows {
		s, err := decode[domain.Source](r[0])
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, e
}
func (d *DB) ListSources(ctx context.Context) ([]domain.Source, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.sources()
}
func (d *DB) PutSource(ctx context.Context, s domain.Source) error {
	if _, e := domain.CanonicalURL(s.URL); e != nil {
		return e
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.tx(ctx, func() error {
		// Conditional requests and retry state belong to the previous URL.
		if e := d.sql.Exec("DELETE FROM source_state WHERE source_id=? AND EXISTS (SELECT 1 FROM sources WHERE id=? AND json_extract(data,'$.url')<>?)", s.ID, s.ID, s.URL); e != nil {
			return e
		}
		if e := d.sql.Exec("INSERT INTO sources(id,data) VALUES(?,?) ON CONFLICT(id) DO UPDATE SET data=excluded.data", s.ID, encode(s)); e != nil {
			return e
		}
		return d.reclassify()
	})
}
func (d *DB) assignments() ([]domain.Assignment, error) {
	rows, e := d.sql.Query("SELECT source_id,category_id,rule FROM assignments")
	out := []domain.Assignment{}
	for _, r := range rows {
		rule, err := decode[domain.Rule](r[2])
		if err != nil {
			return nil, err
		}
		out = append(out, domain.Assignment{SourceID: domain.ID(r[0]), CategoryID: domain.ID(r[1]), Rule: rule})
	}
	return out, e
}
func (d *DB) ListAssignments(ctx context.Context) ([]domain.Assignment, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.assignments()
}
func (d *DB) classify(article domain.Article) error {
	state, err := d.classifyFollows(article)
	if err != nil {
		return err
	}
	roles, err := d.sql.Query("SELECT role,category_id FROM feature_categories")
	if err != nil {
		return err
	}
	roleByCategory := map[string]string{}
	for _, r := range roles {
		roleByCategory[r[1]] = r[0]
	}
	if e := d.sql.Exec("DELETE FROM article_categories WHERE article_id=?", article.ID); e != nil {
		return e
	}
	rows, e := d.sql.Query("SELECT a.category_id,a.rule,a.source_id,EXISTS(SELECT 1 FROM follow_assignments fa WHERE fa.source_id=a.source_id AND fa.category_id=a.category_id),EXISTS(SELECT 1 FROM follow_custom_rules fc WHERE fc.source_id=a.source_id AND fc.category_id=a.category_id) FROM assignments a JOIN article_sources s ON a.source_id=s.source_id JOIN sources src ON src.id=s.source_id WHERE s.article_id=? AND json_extract(src.data,'$.enabled')=1", article.ID)
	if e != nil {
		return e
	}
	for _, r := range rows {
		rule, e := decode[domain.Rule](r[1])
		if e != nil {
			return e
		}
		role := roleByCategory[r[0]]
		source := state.sources[domain.ID(r[2])]
		matchesCategory := domain.MatchArticle(rule, article)
		discovery := role == "mmos" && source.Discovery && matchesCategory
		include := matchesCategory
		if role != "" && r[3] == "1" {
			// Feature-owned assignments route follows; their defaults must not
			// silently constrain the editable follow matcher a second time.
			include = state.active[role] || discovery
			if r[4] == "1" && !matchesCategory {
				include = false
			}
		}
		if !include {
			continue
		}
		if discovery {
			if e = d.sql.Exec("INSERT OR IGNORE INTO article_discovery(article_id) VALUES(?)", article.ID); e != nil {
				return e
			}
		}
		if e = d.sql.Exec("INSERT OR IGNORE INTO article_categories(article_id,category_id) VALUES(?,?)", article.ID, r[0]); e != nil {
			return e
		}

	}
	return nil
}
func (d *DB) reclassify() error {
	rows, e := d.sql.Query("SELECT data FROM articles")
	if e != nil {
		return e
	}
	for _, r := range rows {
		a, e := decode[domain.Article](r[0])
		if e != nil {
			return e
		}
		if e = d.classify(a); e != nil {
			return e
		}
	}
	return nil
}
func (d *DB) SetAssignment(ctx context.Context, a domain.Assignment) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.tx(ctx, func() error {
		if e := d.sql.Exec("INSERT INTO assignments(source_id,category_id,rule) VALUES(?,?,?) ON CONFLICT(source_id,category_id) DO UPDATE SET rule=excluded.rule", a.SourceID, a.CategoryID, encode(a.Rule)); e != nil {
			return e
		}
		if e := d.sql.Exec("INSERT OR IGNORE INTO follow_custom_rules(source_id,category_id) SELECT source_id,category_id FROM follow_assignments WHERE source_id=? AND category_id=?", a.SourceID, a.CategoryID); e != nil {
			return e
		}
		return d.reclassify()
	})
}
func (d *DB) RemoveAssignment(ctx context.Context, sourceID, categoryID domain.ID) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.tx(ctx, func() error {
		if e := d.sql.Exec("DELETE FROM assignments WHERE source_id=? AND category_id=?", sourceID, categoryID); e != nil {
			return e
		}
		return d.reclassify()
	})
}
