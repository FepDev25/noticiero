package domain

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"time"
)

type Translation struct {
	Hash             string    `json:"hash"`
	Title            string    `json:"title"`
	Excerpt          string    `json:"excerpt"`
	BodyHTML         string    `json:"bodyHtml"`
	DetectedLanguage string    `json:"detectedLanguage"`
	CreatedAt        time.Time `json:"createdAt"`
}
type TranslationUsage struct {
	Month string `json:"month"`
	Used  int    `json:"used"`
	Limit int    `json:"limit"`
}

func ArticleContentHash(a Article) string {
	raw, _ := json.Marshal([]string{a.URL, a.Title, a.Excerpt, a.BodyHTML})
	return fmt.Sprintf("%x", sha256.Sum256(raw))
}
