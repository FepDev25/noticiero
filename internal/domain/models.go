package domain

import (
	"crypto/rand"
	"encoding/hex"
	"time"
)

type ID string
type SourceKind string
type ContentKind string
type Category struct {
	ParentID ID     `json:"parentId,omitempty"`
	ID       ID     `json:"id"`
	Name     string `json:"name"`
	Rank     int    `json:"rank"`
}
type Rule struct {
	Terms         []string `json:"terms"`
	Topics        []string `json:"topics,omitempty"`
	Paths         []string `json:"paths,omitempty"`
	ExcludeTerms  []string `json:"excludeTerms,omitempty"`
	ExcludeTopics []string `json:"excludeTopics,omitempty"`
	ExcludePaths  []string `json:"excludePaths,omitempty"`
}
type Assignment struct {
	SourceID   ID   `json:"sourceId"`
	CategoryID ID   `json:"categoryId"`
	Rule       Rule `json:"rule"`
}
type Source struct {
	FollowScope   string        `json:"followScope,omitempty"`
	Discovery     bool          `json:"discovery,omitempty"`
	ID            ID            `json:"id"`
	PublisherID   ID            `json:"publisherId"`
	Name          string        `json:"name"`
	URL           string        `json:"url"`
	Language      string        `json:"language"`
	Kind          SourceKind    `json:"kind"`
	Enabled       bool          `json:"enabled"`
	MinInterval   time.Duration `json:"minInterval,omitempty"`
	RecipeID      string        `json:"recipeId,omitempty"`
	CredentialRef string        `json:"credentialRef,omitempty"`
	Categories    []ID          `json:"categories,omitempty"`
	Verified      bool          `json:"verified"`
	Note          string        `json:"note,omitempty"`
}
type Article struct {
	DatePrecision string      `json:"datePrecision,omitempty"`
	ID            ID          `json:"id"`
	PublisherID   ID          `json:"publisherId"`
	Title         string      `json:"title"`
	Topics        []string    `json:"topics,omitempty"`
	URL           string      `json:"url"`
	Excerpt       string      `json:"excerpt"`
	BodyHTML      string      `json:"bodyHtml"`
	Language      string      `json:"language"`
	PublishedAt   *time.Time  `json:"publishedAt"`
	ModifiedAt    *time.Time  `json:"modifiedAt"`
	FirstSeenAt   time.Time   `json:"firstSeenAt"`
	ContentKind   ContentKind `json:"contentKind"`
}
type Entry struct {
	ExternalID string  `json:"externalId"`
	Article    Article `json:"article"`
}
type Validators struct {
	ETag         string `json:"etag"`
	LastModified string `json:"lastModified"`
}
type FetchResult struct {
	Entries     []Entry    `json:"entries"`
	Validators  Validators `json:"validators"`
	NotModified bool       `json:"notModified"`
	CheckedAt   time.Time  `json:"checkedAt"`
}
type SourceStatus struct {
	LatestUpdatedAt   *time.Time `json:"latestUpdatedAt,omitempty"`
	SourceID          ID         `json:"sourceId"`
	LastAttemptAt     *time.Time `json:"lastAttemptAt"`
	LastSuccessAt     *time.Time `json:"lastSuccessAt"`
	LatestPublishedAt *time.Time `json:"latestPublishedAt"`
	NextAttemptAt     *time.Time `json:"nextAttemptAt"`
	ErrorCode         string     `json:"errorCode"`
}
type ListQuery struct {
	FollowID   ID     `json:"followId,omitempty"`
	MMOView    string `json:"mmoView,omitempty"`
	CategoryID ID     `json:"categoryId"`
	SavedOnly  bool   `json:"savedOnly"`
	Search     string `json:"search"`
	Cursor     string `json:"cursor"`
	Limit      int    `json:"limit"`
}
type ArticleRow struct {
	ModifiedAt    *time.Time  `json:"modifiedAt"`
	DatePrecision string      `json:"datePrecision,omitempty"`
	FollowIDs     []ID        `json:"followIds,omitempty"`
	FollowNames   []string    `json:"followNames,omitempty"`
	ID            ID          `json:"id"`
	Title         string      `json:"title"`
	URL           string      `json:"url"`
	Excerpt       string      `json:"excerpt"`
	Language      string      `json:"language"`
	SourceName    string      `json:"sourceName"`
	PublishedAt   *time.Time  `json:"publishedAt"`
	FirstSeenAt   time.Time   `json:"firstSeenAt"`
	CategoryIDs   []ID        `json:"categoryIds"`
	CategoryNames []string    `json:"categoryNames"`
	ContentKind   ContentKind `json:"contentKind"`
	Saved         bool        `json:"saved"`
}
type ArticlePage struct {
	Items      []ArticleRow `json:"items"`
	NextCursor string       `json:"nextCursor"`
}
type SavedArticle struct {
	FollowNames   []string  `json:"followNames,omitempty"`
	Article       Article   `json:"article"`
	SourceName    string    `json:"sourceName"`
	CategoryNames []string  `json:"categoryNames"`
	SavedAt       time.Time `json:"savedAt"`
}

func NewID() ID {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	return ID(hex.EncodeToString(b[:]))
}
