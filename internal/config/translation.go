package config

import (
	"bufio"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var apiKeyPattern = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

func ReadTranslationKey(path string) (string, error) {
	f, e := os.Open(path)
	if errors.Is(e, os.ErrNotExist) {
		return "", nil
	}
	if e != nil {
		return "", errors.New("no se pudo leer la configuración de traducción")
	}
	defer f.Close()
	scan := bufio.NewScanner(io.LimitReader(f, 65537))
	key := ""
	for scan.Scan() {
		line := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(scan.Text()), "export "))
		name, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		name = strings.TrimSpace(name)
		if name != "key" && name != "GOOGLE_TRANSLATE_API_KEY" {
			continue
		}
		value = strings.TrimSpace(value)
		if len(value) > 0 && (value[0] == '\'' || value[0] == '"') {
			quote := value[0]
			end := strings.IndexByte(value[1:], quote)
			if end < 0 {
				return "", errors.New("formato de clave de traducción inválido")
			}
			value = value[1 : end+1]
		} else {
			value = strings.TrimSpace(strings.SplitN(value, " #", 2)[0])
		}
		if value != "" && !apiKeyPattern.MatchString(value) {
			return "", errors.New("formato de clave de traducción inválido")
		}
		key = value
	}
	if scan.Err() != nil {
		return "", errors.New("configuración de traducción demasiado grande o inválida")
	}
	return key, nil
}
func TranslationKey(configDir string) (string, string, error) {
	if value := strings.TrimSpace(os.Getenv("GOOGLE_TRANSLATE_API_KEY")); value != "" {
		if !apiKeyPattern.MatchString(value) {
			return "", "", errors.New("clave de traducción inválida")
		}
		return value, "variable de entorno", nil
	}
	// A local development .env takes precedence over the installed copy.
	for _, p := range []string{".env", filepath.Join(configDir, "translation.env")} {
		v, e := ReadTranslationKey(p)
		if e != nil {
			return "", "", e
		}
		if v != "" {
			return v, "archivo .env", nil
		}
	}
	return "", "", nil
}
