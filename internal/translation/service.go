package translation

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	stdhtml "html"
	"io"
	"mi-noticiero/internal/domain"
	"mi-noticiero/internal/reader"
	"mi-noticiero/internal/store"
	"net/http"
	"reflect"
	"time"
	"unicode/utf8"
)

const Endpoint = "https://translation.googleapis.com/language/translate/v2"

type Result struct {
	View     reader.View `json:"view"`
	Cached   bool        `json:"cached"`
	Provider string      `json:"provider"`
}
type Service struct {
	db       *store.DB
	client   *http.Client
	key      func() (string, error)
	endpoint string
	gate     chan struct{}
}

func New(db *store.DB, client *http.Client, key func() (string, error)) *Service {
	copy := *client
	copy.CheckRedirect = func(*http.Request, []*http.Request) error {
		return errors.New("redirección de traducción no admitida")
	}
	if copy.Timeout == 0 || copy.Timeout > 20*time.Second {
		copy.Timeout = 20 * time.Second
	}
	return &Service{db: db, client: &copy, key: key, endpoint: Endpoint, gate: make(chan struct{}, 1)}
}
func (s *Service) Translate(ctx context.Context, original reader.View) (Result, error) {
	select {
	case s.gate <- struct{}{}:
		defer func() { <-s.gate }()
	case <-ctx.Done():
		return Result{}, errors.New("traducción cancelada")
	}
	a := original.Article
	raw, _ := json.Marshal([]string{"google-nmt-v2-html2", "es", a.URL, a.Title, a.Excerpt, a.BodyHTML})
	hash := fmt.Sprintf("%x", sha256.Sum256(raw))
	if cached, e := s.db.GetTranslation(ctx, hash); e == nil {
		return materialize(original, cached, true)
	}
	key, e := s.key()
	if e != nil {
		return Result{}, errors.New("no se pudo leer la clave de traducción")
	}
	if key == "" {
		return Result{}, errors.New("configura la clave de Google Translation en Personalizar o en .env")
	}
	chunks, e := splitHTML(a.BodyHTML, 5000)
	if e != nil {
		return Result{}, e
	}
	q := []string{stdhtml.EscapeString(a.Title)}
	excerptIndex := -1
	if a.Excerpt != "" {
		excerptIndex = len(q)
		q = append(q, stdhtml.EscapeString(a.Excerpt))
	}
	bodyStart := len(q)
	q = append(q, chunks...)
	// Very long headlines/excerpts use the same balanced fragment algorithm.
	if utf8.RuneCountInString(q[0]) > 5000 || (excerptIndex >= 0 && utf8.RuneCountInString(q[excerptIndex]) > 5000) {
		return Result{}, errors.New("título o extracto demasiado largo para traducir")
	}
	count := 0
	for _, v := range q {
		count += utf8.RuneCountInString(v)
	}
	if count > 100000 {
		return Result{}, errors.New("esta noticia supera el límite de 100.000 caracteres por traducción")
	}
	if e = s.db.ReserveTranslation(ctx, time.Now(), count); e != nil {
		return Result{}, e
	}
	translated := []string{}
	detected := ""
	for start := 0; start < len(q); {
		end, total := start, 0
		for end < len(q) && end-start < 128 {
			n := utf8.RuneCountInString(q[end])
			if end > start && total+n > 20000 {
				break
			}
			total += n
			end++
		}
		texts, lang, e := s.request(ctx, key, q[start:end])
		if e != nil {
			return Result{}, e
		}
		if detected == "" {
			detected = lang
		}
		translated = append(translated, texts...)
		start = end
	}
	t := domain.Translation{Hash: hash, Title: domain.PlainText(translated[0]), DetectedLanguage: detected, CreatedAt: time.Now().UTC()}
	if excerptIndex >= 0 {
		t.Excerpt = domain.PlainText(translated[excerptIndex])
	}
	joined, e := joinHTML(translated[bodyStart:])
	if e != nil {
		return Result{}, errors.New("no se pudo reconstruir la noticia traducida")
	}
	t.BodyHTML, e = reader.Sanitize(joined, a.URL)
	if e != nil {
		return Result{}, errors.New("no se pudo preparar el texto traducido")
	}
	if e = s.db.PutTranslation(ctx, t); e != nil {
		return Result{}, errors.New("no se pudo guardar la traducción localmente")
	}
	return materialize(original, t, false)
}
func materialize(v reader.View, t domain.Translation, cached bool) (Result, error) {
	v.Article.Title = t.Title
	v.Article.Excerpt = t.Excerpt
	v.Article.BodyHTML = t.BodyHTML
	v.Article.Language = "es"
	safe, e := reader.Sanitize(v.Article.BodyHTML, v.Article.URL)
	if e != nil {
		return Result{}, e
	}
	v.Article.BodyHTML = safe
	v.Notice = "Traducción automática al español por Google Cloud Translation (NMT). Puede contener errores. " + v.Notice
	return Result{View: v, Cached: cached, Provider: "Google Cloud Translation"}, nil
}
func (s *Service) request(ctx context.Context, key string, q []string) ([]string, string, error) {
	var body bytes.Buffer
	enc := json.NewEncoder(&body)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(map[string]any{"q": q, "target": "es", "format": "html", "model": "nmt"})
	req, e := http.NewRequestWithContext(ctx, http.MethodPost, s.endpoint, &body)
	if e != nil {
		return nil, "", errors.New("no se pudo preparar la traducción")
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	req.Header.Set("X-Goog-Api-Key", key)
	resp, e := s.client.Do(req)
	if e != nil {
		return nil, "", errors.New("no se pudo conectar con Google Translation; el original sigue disponible")
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		message := "Google Translation no pudo procesar la noticia"
		switch resp.StatusCode {
		case 400:
			message = "Google rechazó la solicitud de traducción"
		case 401, 403:
			message = "Google rechazó el acceso: revisa clave, API habilitada, facturación o cuota del proyecto"
		case 429:
			message = "Google alcanzó su límite de solicitudes; inténtalo más tarde"
		}
		return nil, "", errors.New(message)
	}
	raw, e := io.ReadAll(io.LimitReader(resp.Body, 2<<20+1))
	if e != nil || len(raw) > 2<<20 {
		return nil, "", errors.New("respuesta de traducción demasiado grande o incompleta")
	}
	var data struct {
		Data struct {
			Translations []struct {
				Text     string `json:"translatedText"`
				Language string `json:"detectedSourceLanguage"`
			} `json:"translations"`
		} `json:"data"`
	}
	if json.Unmarshal(raw, &data) != nil || len(data.Data.Translations) != len(q) {
		return nil, "", errors.New("respuesta de Google Translation incompleta")
	}
	out := []string{}
	lang := ""
	for index, t := range data.Data.Translations {
		if expected := markerSet(q[index]); len(expected) > 0 && !reflect.DeepEqual(expected, markerSet(t.Text)) {
			return nil, "", errors.New("Google no conservó la estructura de la noticia; el original sigue disponible")
		}
		if t.Text == "" {
			return nil, "", errors.New("Google devolvió una traducción vacía")
		}
		out = append(out, t.Text)
		if lang == "" {
			lang = t.Language
		}
	}
	return out, lang, nil
}
