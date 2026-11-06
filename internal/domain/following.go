package domain

import (
	"errors"
	"strings"
	"time"
)

type FollowMatcher struct {
	SourceID ID   `json:"sourceId"`
	Rule     Rule `json:"rule"`
}
type Follow struct {
	ID          ID              `json:"id"`
	Name        string          `json:"name"`
	Scope       string          `json:"scope"`
	Enabled     bool            `json:"enabled"`
	Platforms   []string        `json:"platforms"`
	OfficialURL string          `json:"officialUrl"`
	Coverage    string          `json:"coverage,omitempty"`
	Matchers    []FollowMatcher `json:"matchers"`
}
type FeatureBundle struct {
	Version     string       `json:"version"`
	Categories  []Category   `json:"categories"`
	Sources     []Source     `json:"sources"`
	Assignments []Assignment `json:"assignments"`
	Follows     []Follow     `json:"follows"`
}

func ValidateFollow(f Follow) error {
	if f.ID == "" {
		return errors.New("identificador de seguimiento vacío")
	}
	if strings.TrimSpace(f.Name) == "" || len(f.Name) > 100 {
		return errors.New("nombre de seguimiento inválido")
	}
	if f.Scope != "games" && f.Scope != "mmos" {
		return errors.New("sección de seguimiento inválida")
	}
	if f.OfficialURL != "" {
		if _, e := CanonicalURL(f.OfficialURL); e != nil {
			return e
		}
	}
	if len(f.Matchers) > 50 {
		return errors.New("demasiadas reglas de seguimiento")
	}
	for _, m := range f.Matchers {
		if m.SourceID == "" {
			return errors.New("elige una fuente para cada regla")
		}
		for _, values := range [][]string{m.Rule.Terms, m.Rule.Topics, m.Rule.Paths, m.Rule.ExcludeTerms, m.Rule.ExcludeTopics, m.Rule.ExcludePaths} {
			if len(values) > 64 {
				return errors.New("demasiados términos por regla")
			}
			for _, v := range values {
				if len(v) > 200 {
					return errors.New("término demasiado largo")
				}
			}
		}
		for _, v := range append(append([]string(nil), m.Rule.Paths...), m.Rule.ExcludePaths...) {
			if v = strings.TrimSpace(v); v != "" && !strings.HasPrefix(v, "/") {
				return errors.New("las secciones deben comenzar con /")
			}
		}

	}
	return nil
}
func EffectiveTime(a Article) time.Time {
	if a.PublishedAt != nil {
		return *a.PublishedAt
	}
	if a.ModifiedAt != nil {
		return *a.ModifiedAt
	}
	return a.FirstSeenAt
}
