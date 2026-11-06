package platform

import "testing"

func TestOpenOriginalRejectsNonHTTP(t *testing.T) {
	for _, raw := range []string{"file:///tmp/x", "javascript:alert(1)", "/relative", ":bad", "https://user:password@example.com"} {
		t.Run(raw, func(t *testing.T) {
			if err := ValidateOriginal(raw); err == nil {
				t.Fatalf("accepted unsafe URL %q", raw)
			}
		})
	}
	if err := ValidateOriginal("https://example.com/news?id=2"); err != nil {
		t.Fatal(err)
	}
}

func TestPathsUsesAbsoluteXDGDirectories(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	p, err := Paths()
	if err != nil {
		t.Fatal(err)
	}
	if p.DataDir == p.ConfigDir || p.ConfigDir == p.StateDir {
		t.Fatal("XDG directories conflated")
	}
}
