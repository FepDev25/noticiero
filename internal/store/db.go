package store

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"mi-noticiero/internal/sqlite"
	"os"
	"path/filepath"
	"sync"
)

//go:embed migrations/001_initial.sql
var schema string

//go:embed migrations/002_following.sql
var followSchema string

//go:embed migrations/003_subsections.sql
var subsectionSchema string

//go:embed migrations/004_translation.sql
var translationSchema string

//go:embed migrations/005_newspaper.sql
var newspaperSchema string

type DB struct {
	mu  sync.Mutex
	sql *sqlite.Conn
}

func Open(path string) (*DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, err
	}
	c, err := sqlite.Open(path)
	if err != nil {
		return nil, err
	}
	if err = c.Script(schema + "\n" + followSchema + "\n" + subsectionSchema + "\n" + translationSchema + "\n" + newspaperSchema); err != nil {
		c.Close()
		return nil, err
	}
	return &DB{sql: c}, nil
}
func (d *DB) Close() error              { d.mu.Lock(); defer d.mu.Unlock(); return d.sql.Close() }
func encode(v any) string               { b, _ := json.Marshal(v); return string(b) }
func decode[T any](s string) (T, error) { var v T; err := json.Unmarshal([]byte(s), &v); return v, err }
func (d *DB) tx(ctx context.Context, fn func() error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := d.sql.Exec("BEGIN IMMEDIATE"); err != nil {
		return err
	}
	if err := fn(); err != nil {
		_ = d.sql.Exec("ROLLBACK")
		return err
	}
	if err := ctx.Err(); err != nil {
		_ = d.sql.Exec("ROLLBACK")
		return err
	}
	if err := d.sql.Exec("COMMIT"); err != nil {
		_ = d.sql.Exec("ROLLBACK")
		return err
	}
	return nil
}
func (d *DB) one(q string, args ...any) (string, error) {
	rows, err := d.sql.Query(q, args...)
	if err != nil {
		return "", err
	}
	if len(rows) == 0 {
		return "", errors.New("no encontrado")
	}
	return rows[0][0], nil
}
func (d *DB) Metadata(ctx context.Context, key string) (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.one("SELECT value FROM metadata WHERE key=?", key)
}
func (d *DB) SetMetadata(ctx context.Context, key, value string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.sql.Exec("INSERT OR REPLACE INTO metadata(key,value) VALUES(?,?)", key, value)
}
