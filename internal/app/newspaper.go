package app

import (
	"context"
	"errors"
	"mi-noticiero/internal/domain"
	"mi-noticiero/internal/newspaper"
	"mi-noticiero/internal/reader"
	"mi-noticiero/internal/translation"
	"time"
)

func (s *Service) CreateNewspaper(token string, selection domain.NewspaperSelection) (domain.NewspaperEdition, error) {
	if token == "" || len(token) > 100 {
		return domain.NewspaperEdition{}, errors.New("solicitud de periódico inválida")
	}
	ctx, cancel := context.WithCancel(s.ctx)
	s.newspaperMu.Lock()
	if s.newspaperCancel != nil {
		s.newspaperCancel()
	}
	s.newspaperCancel = cancel
	s.newspaperToken = token
	s.newspaperMu.Unlock()
	defer func() {
		cancel()
		s.newspaperMu.Lock()
		if s.newspaperToken == token {
			s.newspaperCancel = nil
			s.newspaperToken = ""
		}
		s.newspaperMu.Unlock()
	}()
	return newspaper.New(s.DB, s.client).Create(ctx, selection)
}
func (s *Service) CancelNewspaper(token string) {
	s.newspaperMu.Lock()
	defer s.newspaperMu.Unlock()
	if s.newspaperToken == token && s.newspaperCancel != nil {
		s.newspaperCancel()
	}
}
func (s *Service) TranslateNewspaper(editionID, articleID domain.ID, hash string) (translation.Result, error) {
	ctx, cancel := context.WithTimeout(s.ctx, 55*time.Second)
	defer cancel()
	edition, e := s.DB.GetEdition(ctx, editionID)
	if e != nil {
		return translation.Result{}, e
	}
	for _, item := range edition.Items {
		if item.Article.ID != articleID {
			continue
		}
		if hash != "" && hash != item.ContentHash {
			return translation.Result{}, errors.New("la revisión no coincide con la noticia de esta edición")
		}
		return s.translator.Translate(ctx, reader.View{Article: item.Article, SourceName: item.SourceName, ContentHash: item.ContentHash, Notice: "Traducción de la revisión conservada en esta edición."})
	}
	return translation.Result{}, errors.New("noticia no incluida en esta edición")
}
