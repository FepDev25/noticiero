package app

import (
	"encoding/json"
	"errors"
	"mi-noticiero/internal/domain"
	"mi-noticiero/internal/platform"
)

type Request struct {
	ID     int             `json:"id"`
	Method string          `json:"method"`
	Args   json.RawMessage `json:"args"`
}
type Response struct {
	ID     int    `json:"id"`
	Result any    `json:"result"`
	Error  string `json:"error,omitempty"`
}

func (s *Service) Dispatch(raw string) string {
	var req Request
	if e := json.Unmarshal([]byte(raw), &req); e != nil {
		return `{"id":0,"error":"Solicitud inválida"}`
	}
	result, e := s.call(req)
	res := Response{ID: req.ID, Result: result}
	if e != nil {
		res.Error = e.Error()
	}
	b, e := json.Marshal(res)
	if e != nil {
		return `{"id":0,"error":"Respuesta inválida"}`
	}
	return string(b)
}
func (s *Service) call(r Request) (any, error) {
	var args struct {
		EditionID   domain.ID                 `json:"editionId"`
		ImageKey    string                    `json:"imageKey"`
		Token       string                    `json:"token"`
		Selection   domain.NewspaperSelection `json:"selection"`
		ContentHash string                    `json:"contentHash"`
		ID          domain.ID                 `json:"id"`
		FromSaved   bool                      `json:"fromSaved"`
		URL         string                    `json:"url"`
		Enabled     bool                      `json:"enabled"`
		SourceID    domain.ID                 `json:"sourceId"`
		CategoryID  domain.ID                 `json:"categoryId"`
		Ref         string                    `json:"ref"`
		Value       string                    `json:"value"`
	}
	if len(r.Args) > 0 && string(r.Args) != "null" {
		if e := json.Unmarshal(r.Args, &args); e != nil {
			return nil, errors.New("Argumentos inválidos")
		}
	}
	switch r.Method {
	case "newspaperCreate":
		return s.CreateNewspaper(args.Token, args.Selection)
	case "newspaperCancel":
		s.CancelNewspaper(args.Token)
		return nil, nil
	case "newspaperList":
		return s.DB.ListEditions(s.ctx)
	case "newspaperGet":
		return s.DB.GetEdition(s.ctx, args.ID)
	case "newspaperKeep":
		if e := s.DB.KeepEdition(s.ctx, args.ID, args.Enabled); e != nil {
			return nil, e
		}
		_, e := s.DB.GetEdition(s.ctx, args.ID)
		return struct {
			Retained bool `json:"retained"`
		}{e == nil}, nil
	case "newspaperDelete":
		return nil, s.DB.DeleteEdition(s.ctx, args.ID)
	case "newspaperImage":
		return s.DB.EditionImage(s.ctx, args.ID, args.ImageKey)
	case "newspaperSave":
		e := s.DB.SaveEditionArticle(s.ctx, args.EditionID, args.ID)
		if e == nil {
			s.changed()
		}
		return nil, e
	case "newspaperTranslate":
		return s.TranslateNewspaper(args.EditionID, args.ID, args.ContentHash, args.Token)
	case "bootstrap":
		return s.Bootstrap()
	case "list":
		var q domain.ListQuery
		if e := json.Unmarshal(r.Args, &q); e != nil {
			return nil, e
		}
		return s.ListArticles(q)
	case "translate":
		return s.TranslateArticle(args.ID, args.FromSaved, args.ContentHash)
	case "article":
		return s.GetArticle(args.ID, args.FromSaved)
	case "save":
		return nil, s.SaveArticle(args.ID)
	case "unsave":
		return nil, s.UnsaveArticle(args.ID)
	case "open":
		return nil, s.OpenOriginal(args.ID, args.FromSaved)
	case "openLink":
		return nil, platform.OpenOriginal(args.URL)
	case "putFollow":
		var f domain.Follow
		if e := json.Unmarshal(r.Args, &f); e != nil {
			return nil, e
		}
		return s.PutFollow(f)
	case "deleteFollow":
		return nil, s.DeleteFollow(args.ID)
	case "setFollowEnabled":
		return nil, s.SetFollowEnabled(args.ID, args.Enabled)
	case "putCategory":
		var c domain.Category
		if e := json.Unmarshal(r.Args, &c); e != nil {
			return nil, e
		}
		return s.PutCategory(c)
	case "deleteCategory":
		return nil, s.DeleteCategory(args.ID)
	case "setSourceEnabled":
		return nil, s.SetSourceEnabled(args.ID, args.Enabled)
	case "discover":
		return s.DiscoverFeeds(args.URL)
	case "addFeed":
		return s.AddFeed(args.URL, args.CategoryID)
	case "setAssignment":
		var a domain.Assignment
		if e := json.Unmarshal(r.Args, &a); e != nil {
			return nil, e
		}
		return nil, s.SetAssignment(a)
	case "removeAssignment":
		return nil, s.RemoveAssignment(args.SourceID, args.CategoryID)
	case "setCredential":
		return nil, s.SetCredential(args.Ref, args.Value)
	case "deleteCredential":
		return nil, s.DeleteCredential(args.Ref)
	default:
		return nil, errors.New("Acción no disponible")
	}
}
