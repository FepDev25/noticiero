package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
)

type Credentials struct {
	mu     sync.Mutex
	path   string
	values map[string]string
}

func OpenCredentials(dir string) (*Credentials, error) {
	if e := os.MkdirAll(dir, 0700); e != nil {
		return nil, e
	}
	c := &Credentials{path: filepath.Join(dir, "credentials.json"), values: map[string]string{}}
	b, e := os.ReadFile(c.path)
	if errors.Is(e, os.ErrNotExist) {
		return c, nil
	}
	if e != nil {
		return nil, e
	}
	if e = json.Unmarshal(b, &c.values); e != nil {
		return nil, errors.New("configuración de credenciales inválida")
	}
	if c.values == nil {
		c.values = map[string]string{}
	}
	return c, nil
}
func (c *Credentials) Get(ref string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.values[ref], nil
}
func (c *Credentials) Set(ref, value string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if ref != "guardian" && ref != "google-translate" {
		return errors.New("proveedor de credencial no admitido")
	}
	next := map[string]string{}
	for k, v := range c.values {
		next[k] = v
	}
	if value == "" {
		delete(next, ref)
	} else {
		next[ref] = value
	}
	b, e := json.Marshal(next)
	if e != nil {
		return e
	}
	f, e := os.CreateTemp(filepath.Dir(c.path), ".credentials-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	if _, e = f.Write(b); e != nil {
		f.Close()
		return e
	}
	if e = f.Close(); e != nil {
		return e
	}
	if e = os.Rename(f.Name(), c.path); e != nil {
		return e
	}
	c.values = next
	return nil
}
func (c *Credentials) Delete(ref string) error { return c.Set(ref, "") }
