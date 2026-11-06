package sources

import (
	"mi-noticiero/internal/catalog"
	"mi-noticiero/internal/config"
	"net/http"
)

func NewRegistry(client *http.Client, credentials *config.Credentials, c catalog.Catalog) *Registry {
	r := &Registry{}
	r.Register("feed", NewFeedAdapter(client))
	r.Register("guardian", NewGuardianAdapter(client, func() (string, error) { return credentials.Get("guardian") }))
	r.Register("site", NewSiteAdapter(client, c.Recipes))
	return r
}
