package domain

import "time"

type NewspaperSelection struct {
	CategoryIDs []ID `json:"categoryIds"`
	SourceIDs   []ID `json:"sourceIds"`
	Limit       int  `json:"limit"`
}
type NewspaperCandidate struct {
	Article       Article
	Source        Source
	CategoryIDs   []ID
	CategoryNames []string
	Rank          int
}
type NewspaperItem struct {
	Article      Article `json:"article"`
	SourceName   string  `json:"sourceName"`
	Section      string  `json:"section"`
	CategoryIDs  []ID    `json:"categoryIds"`
	ImageKey     string  `json:"imageKey,omitempty"`
	ImageCaption string  `json:"imageCaption,omitempty"`
	ImageCredit  string  `json:"imageCredit,omitempty"`
	Method       string  `json:"method"`
	ContentHash  string  `json:"contentHash"`
}
type NewspaperEdition struct {
	ID        ID                 `json:"id"`
	Title     string             `json:"title"`
	CreatedAt time.Time          `json:"createdAt"`
	Kept      bool               `json:"kept"`
	Selection NewspaperSelection `json:"selection"`
	Items     []NewspaperItem    `json:"items"`
	Examined  int                `json:"examined"`
	Omitted   int                `json:"omitted"`
}
type NewspaperSummary struct {
	ID        ID        `json:"id"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"createdAt"`
	Kept      bool      `json:"kept"`
	Count     int       `json:"count"`
}
type NewspaperImage struct {
	Key       string `json:"key"`
	DataURL   string `json:"dataUrl"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
	SourceURL string `json:"sourceUrl"`
}
