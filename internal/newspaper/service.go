package newspaper

import (
	"context"
	"errors"
	"mi-noticiero/internal/domain"
	"mi-noticiero/internal/store"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
)

type Service struct {
	db     *store.DB
	client *http.Client
}

func New(db *store.DB, c *http.Client) *Service { return &Service{db: db, client: c} }
func (s *Service) Create(parent context.Context, selection domain.NewspaperSelection) (domain.NewspaperEdition, error) {
	if selection.Limit == 0 {
		selection.Limit = 12
	}
	if selection.Limit < 1 || selection.Limit > 36 || len(selection.CategoryIDs) > 100 || len(selection.SourceIDs) > 100 {
		return domain.NewspaperEdition{}, errors.New("selección de periódico inválida")
	}
	ctx, cancel := context.WithTimeout(parent, 50*time.Second)
	defer cancel()
	candidates, e := s.db.NewspaperCandidates(ctx, selection, 180)
	if e != nil {
		return domain.NewspaperEdition{}, e
	}
	// Interleave sections before enrichment to prevent a busy first category from
	// consuming the whole edition. Final sorting restores Ecuador/section priority.
	candidates = balanced(candidates)
	edition := domain.NewspaperEdition{ID: domain.NewID(), Title: "El Noticiero", CreatedAt: time.Now().UTC(), Selection: selection, Items: []domain.NewspaperItem{}}
	type result struct {
		index int
		item  domain.NewspaperItem
		image domain.NewspaperImage
		ok    bool
	}
	results := make([]result, 0)
	images := []domain.NewspaperImage{}
	// Small batches keep network concurrency at three and stop after enough full
	// articles. Candidate indices, never completion order, determine the edition.
	for start := 0; start < len(candidates) && len(results) < selection.Limit; start += 3 {
		if ctx.Err() != nil {
			break
		}
		end := start + 3
		if end > len(candidates) {
			end = len(candidates)
		}
		batch := make([]result, end-start)
		var workers sync.WaitGroup
		for i := start; i < end; i++ {
			workers.Add(1)
			go func(index int) {
				defer workers.Done()
				item, img, ok := s.prepare(ctx, candidates[index], selection)
				batch[index-start] = result{index, item, img, ok}
			}(i)
		}
		workers.Wait()
		for _, r := range batch {
			edition.Examined++
			if !r.ok {
				edition.Omitted++
				continue
			}
			if len(results) < selection.Limit {
				results = append(results, r)
			}
		}
	}
	if parent.Err() != nil {
		return domain.NewspaperEdition{}, errors.New("preparación del periódico cancelada")
	}
	if len(results) == 0 {
		if ctx.Err() != nil {
			return domain.NewspaperEdition{}, errors.New("no se pudo completar la edición a tiempo; prueba con menos fuentes")
		}
		return domain.NewspaperEdition{}, errors.New("no se encontraron artículos completos para esta selección; elige otras fuentes o temas")
	}
	sort.SliceStable(results, func(i, j int) bool {
		a, b := candidates[results[i].index], candidates[results[j].index]
		if a.Rank != b.Rank {
			return a.Rank < b.Rank
		}
		return results[i].index < results[j].index
	})
	for _, r := range results {
		edition.Items = append(edition.Items, r.item)
		if r.image.Key != "" {
			images = append(images, r.image)
		}
	}
	// The work deadline may have elapsed after usable articles arrived. Persist the
	// completed subset under the caller's still-live context, never a partial row.
	if e = s.db.PutEdition(parent, edition, images); e != nil {
		return domain.NewspaperEdition{}, e
	}
	return edition, nil
}
func balanced(in []domain.NewspaperCandidate) []domain.NewspaperCandidate {
	groups := map[int][]domain.NewspaperCandidate{}
	ranks := []int{}
	for _, c := range in {
		if _, ok := groups[c.Rank]; !ok {
			ranks = append(ranks, c.Rank)
		}
		groups[c.Rank] = append(groups[c.Rank], c)
	}
	sort.Ints(ranks)
	out := make([]domain.NewspaperCandidate, 0, len(in))
	for len(out) < len(in) {
		for _, rank := range ranks {
			if len(groups[rank]) > 0 {
				out = append(out, groups[rank][0])
				groups[rank] = groups[rank][1:]
			}
		}
	}
	return out
}
func (s *Service) prepare(ctx context.Context, c domain.NewspaperCandidate, selection domain.NewspaperSelection) (domain.NewspaperItem, domain.NewspaperImage, bool) {
	a := c.Article
	none := domain.NewspaperImage{}
	// Verified gates site-specific connectors, as it does in sources.siteAdapter.
	// Feeds installed by older releases can legitimately retain false here; their
	// supplied bodies and supported publisher HTML still undergo Extract validation.
	if (c.Source.Kind == "site" && !c.Source.Verified) || isLive(a.URL) || strings.TrimSpace(a.Title) == "" {
		return domain.NewspaperItem{}, none, false
	}
	var raw []byte
	if safeURL(a.URL, "article") == nil {
		body, final, e := download(ctx, s.client, a.URL, "article", 3<<20)
		if e == nil {
			if isLive(final) {
				return domain.NewspaperItem{}, none, false
			}
			raw = body
		} else if a.ContentKind != "body" || !completeRSS(a.BodyHTML) {
			return domain.NewspaperItem{}, none, false
		}
	}
	extracted, e := Extract(a, raw)
	if e != nil {
		return domain.NewspaperItem{}, none, false
	}
	a.BodyHTML = extracted.BodyHTML
	a.ContentKind = "body"
	item := domain.NewspaperItem{Article: a, SourceName: c.Source.Name, Section: "Noticias", CategoryIDs: c.CategoryIDs, Method: extracted.Method, ContentHash: domain.ArticleContentHash(a), ImageCaption: extracted.Caption, ImageCredit: extracted.Credit}
	if len(c.CategoryNames) > 0 {
		item.Section = c.CategoryNames[0]
	}
	for i, id := range c.CategoryIDs {
		for _, selected := range selection.CategoryIDs {
			if id == selected && i < len(c.CategoryNames) {
				item.Section = c.CategoryNames[i]
				break
			}
		}
	}
	if extracted.ImageURL != "" {
		if img, e := downloadImage(ctx, s.client, extracted.ImageURL); e == nil {
			item.ImageKey = img.Key
			return item, img, true
		}
	}
	return item, none, true
}
