package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"mi-noticiero/internal/domain"
	"mi-noticiero/internal/store"
)

type SiteRecipe struct {
	CardClass       string   `json:"cardClass,omitempty"`
	Mode            string   `json:"mode,omitempty"`
	ArticlePath     string   `json:"articlePath,omitempty"`
	Limit           int      `json:"limit,omitempty"`
	StoreAppID      string   `json:"storeAppId,omitempty"`
	ExpectedTitle   string   `json:"expectedTitle,omitempty"`
	ID              string   `json:"id"`
	ListURL         string   `json:"listUrl"`
	LinkSelector    string   `json:"linkSelector"`
	ArticleSelector string   `json:"articleSelector"`
	DateSelector    string   `json:"dateSelector"`
	DateLayout      string   `json:"dateLayout"`
	Domains         []string `json:"domains"`
}
type Catalog struct {
	Subsections domain.SubsectionDefaults `json:"subsections"`
	Feature     domain.FeatureBundle      `json:"feature"`
	Selection   store.SelectionDefaults   `json:"selection"`
	Sources     []domain.Source           `json:"sources"`
	Categories  []domain.Category         `json:"categories"`
	Recipes     []SiteRecipe              `json:"recipes"`
}

func Parse(b []byte) (Catalog, error) {
	var c Catalog
	if e := json.Unmarshal(b, &c); e != nil {
		return c, e
	}
	if len(c.Categories) == 0 {
		return c, errors.New("catálogo sin categorías")
	}
	return c, nil
}
func Seed(ctx context.Context, db *store.DB, c Catalog) error {
	if v, _ := db.Metadata(ctx, "catalog_seeded"); v == "1" {
		if err := repairLegacyFeedURLs(ctx, db, c); err != nil {
			return err
		}
		if e := db.InstallSelectionDefaults(ctx, c.Selection); e != nil {
			return e
		}
		return installExtensions(ctx, db, c)
	}
	for _, category := range c.Categories {
		if e := db.PutCategory(ctx, category); e != nil {
			return e
		}
	}
	for _, s := range c.Sources {
		if e := db.PutSource(ctx, s); e != nil {
			return e
		}
		for _, id := range s.Categories {
			if e := db.SetAssignment(ctx, domain.Assignment{SourceID: s.ID, CategoryID: id}); e != nil {
				return e
			}
		}
	}
	if err := db.SetMetadata(ctx, "catalog_seeded", "1"); err != nil {
		return err
	}
	if e := db.InstallSelectionDefaults(ctx, c.Selection); e != nil {
		return e
	}
	return installExtensions(ctx, db, c)
}

func installExtensions(ctx context.Context, db *store.DB, c Catalog) error {
	if e := db.InstallFeature(ctx, c.Feature); e != nil {
		return e
	}
	return db.InstallSubsections(ctx, c.Subsections)
}

// Only replace the exact URLs shipped in 0.1. Keep user edits and assignments.
func repairLegacyFeedURLs(ctx context.Context, db *store.DB, c Catalog) error {
	legacy := map[domain.ID]string{
		"universo-ecuador":  "https://www.eluniverso.com/arc/outboundfeeds/rss-subsection/noticias/ecuador?outputType=xml",
		"universo-politica": "https://www.eluniverso.com/arc/outboundfeeds/rss-subsection/noticias/politica?outputType=xml",
	}
	current, err := db.ListSources(ctx)
	if err != nil {
		return err
	}
	for _, source := range current {
		oldURL, known := legacy[source.ID]
		if !known || source.URL != oldURL {
			continue
		}
		for _, replacement := range c.Sources {
			if replacement.ID == source.ID && replacement.PublisherID == source.PublisherID && replacement.Kind == source.Kind && replacement.URL != oldURL {
				source.URL = replacement.URL
				if err := db.PutSource(ctx, source); err != nil {
					return err
				}
				break
			}
		}
	}
	return nil
}

func AddFeature(c *Catalog, b []byte) error {
	var extra struct {
		Feature domain.FeatureBundle `json:"feature"`
		Recipes []SiteRecipe         `json:"recipes"`
	}
	if e := json.Unmarshal(b, &extra); e != nil {
		return e
	}
	c.Feature = extra.Feature
	c.Recipes = append(c.Recipes, extra.Recipes...)
	return nil
}
func (c Catalog) AllSources() []domain.Source {
	return append(append(append([]domain.Source(nil), c.Sources...), c.Feature.Sources...), c.Subsections.Sources...)
}
