package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCredentialsFileModeAndRedaction(t *testing.T) {
	dir := t.TempDir()
	c, e := OpenCredentials(dir)
	if e != nil {
		t.Fatal(e)
	}
	if e = c.Set("guardian", "secret"); e != nil {
		t.Fatal(e)
	}
	c2, _ := OpenCredentials(dir)
	v, e := c2.Get("guardian")
	if e != nil || v != "secret" {
		t.Fatal(v, e)
	}
	info, e := os.Stat(filepath.Join(dir, "credentials.json"))
	if e != nil || info.Mode().Perm() != 0600 {
		t.Fatal(info, e)
	}
	if e = c2.Delete("guardian"); e != nil {
		t.Fatal(e)
	}
	v, _ = c2.Get("guardian")
	if v != "" {
		t.Fatal("secret survived deletion")
	}
}
