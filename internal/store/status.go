package store

import (
	"context"
	"mi-noticiero/internal/domain"
)

func (d *DB) GetValidators(ctx context.Context, id domain.ID) (domain.Validators, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	v, e := d.one("SELECT validators FROM source_state WHERE source_id=?", id)
	if e != nil {
		return domain.Validators{}, nil
	}
	return decode[domain.Validators](v)
}
func (d *DB) GetStatuses(ctx context.Context) ([]domain.SourceStatus, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	rows, e := d.sql.Query("SELECT status FROM source_state")
	out := []domain.SourceStatus{}
	for _, r := range rows {
		s, err := decode[domain.SourceStatus](r[0])
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, e
}
func (d *DB) SetStatus(ctx context.Context, s domain.SourceStatus) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.sql.Exec("INSERT INTO source_state(source_id,status,validators) VALUES(?,?,'{}') ON CONFLICT(source_id) DO UPDATE SET status=excluded.status", s.SourceID, encode(s))
}
