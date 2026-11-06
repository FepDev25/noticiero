package domain

import "time"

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
