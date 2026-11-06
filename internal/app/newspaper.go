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
	if at, ok := s.newspaperCancelled[token]; ok && time.Since(at) < time.Minute {
		s.newspaperMu.Unlock()
		cancel()
		return domain.NewspaperEdition{}, errors.New("preparación del periódico cancelada")
	}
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
	if token == "" || len(token) > 100 {
		return
	}
	s.newspaperMu.Lock()
	defer s.newspaperMu.Unlock()
	if s.newspaperCancelled == nil {
		s.newspaperCancelled = make(map[string]time.Time)
	}
	now := time.Now()
	oldest := ""
	oldestAt := now
	for key, at := range s.newspaperCancelled {
		if now.Sub(at) > time.Minute {
			delete(s.newspaperCancelled, key)
		} else if at.Before(oldestAt) {
			oldest = key
			oldestAt = at
		}
	}
	if len(s.newspaperCancelled) >= 128 && oldest != "" {
		delete(s.newspaperCancelled, oldest)
	}
	s.newspaperCancelled[token] = now
	if s.newspaperToken == token && s.newspaperCancel != nil {
		s.newspaperCancel()
	}
	if s.newspaperTranslationToken == token && s.newspaperTranslationCancel != nil {
		s.newspaperTranslationCancel()
	}
}
func (s *Service) TranslateNewspaper(editionID, articleID domain.ID, hash string, requestToken ...string) (translation.Result, error) {
	ctx, cancel := context.WithTimeout(s.ctx, 55*time.Second)
	token := string(domain.NewID())
	if len(requestToken) > 0 && requestToken[0] != "" {
		token = requestToken[0]
	}
	if len(token) > 100 {
		cancel()
		return translation.Result{}, errors.New("solicitud de traducción inválida")
	}
	s.newspaperMu.Lock()
	if at, ok := s.newspaperCancelled[token]; ok && time.Since(at) < time.Minute {
		s.newspaperMu.Unlock()
		cancel()
		return translation.Result{}, errors.New("traducción cancelada")
	}
	if s.newspaperTranslationCancel != nil {
		s.newspaperTranslationCancel()
	}
	s.newspaperTranslationToken = token
	s.newspaperTranslationCancel = cancel
	s.newspaperMu.Unlock()
	defer func() {
		cancel()
		s.newspaperMu.Lock()
		if s.newspaperTranslationToken == token {
			s.newspaperTranslationToken = ""
			s.newspaperTranslationCancel = nil
		}
		s.newspaperMu.Unlock()
	}()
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
