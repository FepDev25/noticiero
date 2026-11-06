package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTranslationEnvParsesKeyWithoutExecutingIt(t *testing.T) {
	p := filepath.Join(t.TempDir(), ".env")
	for _, s := range []string{"key=test-secret\n", "export GOOGLE_TRANSLATE_API_KEY='test-secret'\n", "GOOGLE_TRANSLATE_API_KEY=\"test-secret\" # comment\n"} {
		os.WriteFile(p, []byte(s), 0600)
		v, e := ReadTranslationKey(p)
		if e != nil || v != "test-secret" {
			t.Fatalf("key parsing failed: %v", e)
		}
	}
	os.WriteFile(p, []byte("key=$(do-not-execute)\n"), 0600)
	_, e := ReadTranslationKey(p)
	if e == nil || strings.Contains(e.Error(), "do-not-execute") {
		t.Fatal("invalid key exposed or accepted")
	}
}
func TestTranslationKeyPrivateCredential(t *testing.T) {
	c, _ := OpenCredentials(t.TempDir())
	if e := c.Set("google-translate", "private-test"); e != nil {
		t.Fatal(e)
	}
	v, _ := c.Get("google-translate")
	if v != "private-test" {
		t.Fatal("missing key")
	}
}
