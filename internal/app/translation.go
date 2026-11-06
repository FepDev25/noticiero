package app

import (
	"context"
	"errors"
	"mi-noticiero/internal/config"
	"mi-noticiero/internal/domain"
	"mi-noticiero/internal/reader"
	"mi-noticiero/internal/translation"
	"time"
)

func (s *Service) translationKey() (string, error) { key, _, e := s.translationConfig(); return key, e }
func (s *Service) translationConfig() (string, string, error) {
	key, source, e := config.TranslationKey(s.configDir)
	if e != nil || key != "" {
		return key, source, e
	}
	key, e = s.credentials.Get("google-translate")
	if key != "" {
		source = "configuración privada"
	}
	return key, source, e
}
func (s *Service) TranslateArticle(id domain.ID, fromSaved bool, expectedHash ...string) (translation.Result, error) {
	ctx, cancel := context.WithTimeout(s.ctx, 55*time.Second)
	defer cancel()
	var view reader.View
	var e error
	if fromSaved {
		view, e = s.reader.GetSaved(ctx, id)
	} else {
		view, e = s.reader.Get(ctx, id)
	}
	if e != nil {
		return translation.Result{}, e
	}
	if len(expectedHash) > 0 && expectedHash[0] != "" && expectedHash[0] != view.ContentHash {
		return translation.Result{}, errors.New("la noticia cambió desde que la abriste; vuelve a abrirla antes de traducir")
	}
	return s.translator.Translate(ctx, view)
}
