package app

import (
	"errors"
	"mi-noticiero/internal/domain"
)

func (s *Service) PutFollow(f domain.Follow) (domain.Follow, error) {
	if f.ID == "" {
		f.ID = domain.NewID()
	}
	if e := s.DB.PutFollow(s.ctx, f); e != nil {
		return f, e
	}
	s.changed()
	return f, nil
}
func (s *Service) DeleteFollow(id domain.ID) error {
	if e := s.DB.DeleteFollow(s.ctx, id); e != nil {
		return e
	}
	s.changed()
	return nil
}
func (s *Service) SetFollowEnabled(id domain.ID, enabled bool) error {
	all, e := s.DB.ListFollows(s.ctx)
	if e != nil {
		return e
	}
	for _, f := range all {
		if f.ID == id {
			f.Enabled = enabled
			_, e = s.PutFollow(f)
			return e
		}
	}
	return errors.New("seguimiento no encontrado")
}
