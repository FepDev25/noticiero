package store

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"mi-noticiero/internal/domain"
	"strconv"
	"strings"
)

type listCursor struct {
	Rank  int    `json:"rank"`
	Stamp string `json:"stamp"`
	ID    string `json:"id"`
	Query string `json:"query"`
}

func (d *DB) ListArticles(ctx context.Context, q domain.ListQuery) (domain.ArticlePage, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	out := domain.ArticlePage{Items: []domain.ArticleRow{}}
	if e := ctx.Err(); e != nil {
		return out, e
	}
	limit := q.Limit
	if limit < 1 || limit > 100 {
		limit = 100
	}
	if q.MMOView != "" && q.MMOView != "discover" && q.MMOView != "followed" {
		return out, errors.New("vista MMO inválida")
	}
	if q.SavedOnly && (q.FollowID != "" || q.MMOView != "") {
		return out, errors.New("los filtros de seguimiento no se aplican a guardadas")
	}
	queryKey := string(q.FollowID) + "\x00" + q.MMOView + "\x00" + string(q.CategoryID) + "\x00" + strconv.FormatBool(q.SavedOnly) + "\x00" + domain.Fold(q.Search)
	var position *listCursor
	if q.Cursor != "" {
		b, e := base64.RawURLEncoding.DecodeString(q.Cursor)
		if e != nil {
			return out, errors.New("cursor inválido")
		}
		var c listCursor
		if e = json.Unmarshal(b, &c); e != nil || c.Query != queryKey || c.ID == "" {
			return out, errors.New("cursor inválido para esta consulta")
		}
		position = &c
	}
	var inner string
	args := []any{}
	if q.SavedOnly {
		inner = "SELECT data,article_id AS id,strftime('%Y-%m-%dT%H:%M:%fZ',coalesce(json_extract(data,'$.article.publishedAt'),json_extract(data,'$.article.modifiedAt'),json_extract(data,'$.article.firstSeenAt'))) AS stamp,0 AS rank FROM saved WHERE 1=1"
	} else {
		rank := "0"
		if q.CategoryID == "" {
			rank = "(SELECT min(coalesce(p.rank,c.rank)) FROM article_categories ac JOIN categories c ON c.id=ac.category_id LEFT JOIN category_parents cp ON cp.category_id=c.id LEFT JOIN categories p ON p.id=cp.parent_id WHERE ac.article_id=a.id)"
		}
		inner = "SELECT a.data,a.id,a.published AS stamp," + rank + " AS rank FROM articles a WHERE EXISTS(SELECT 1 FROM article_categories ac WHERE ac.article_id=a.id)"
		if q.CategoryID != "" {
			inner += " AND EXISTS(SELECT 1 FROM article_categories ac WHERE ac.article_id=a.id AND ac.category_id=?)"
			args = append(args, q.CategoryID)
		}
	}
	if q.FollowID != "" {
		inner += " AND EXISTS(SELECT 1 FROM article_follows af JOIN follows f ON f.id=af.follow_id WHERE af.article_id=a.id AND f.id=? AND json_extract(f.data,'$.enabled')=1)"
		args = append(args, q.FollowID)
	}
	if q.MMOView == "discover" {
		inner += " AND EXISTS(SELECT 1 FROM article_discovery ad WHERE ad.article_id=a.id)"
	}
	if q.MMOView == "followed" {
		inner += " AND EXISTS(SELECT 1 FROM article_follows af JOIN follows f ON f.id=af.follow_id WHERE af.article_id=a.id AND json_extract(f.data,'$.enabled')=1 AND json_extract(f.data,'$.scope')='mmos')"
	}
	for _, term := range strings.Fields(domain.Fold(q.Search)) {
		inner += " AND instr(search_text,?)>0"
		args = append(args, term)
	}
	query := "SELECT data,id,stamp,rank FROM (" + inner + ")"
	if position != nil {
		query += " WHERE rank>? OR (rank=? AND stamp<?) OR (rank=? AND stamp=? AND id>?)"
		args = append(args, position.Rank, position.Rank, position.Stamp, position.Rank, position.Stamp, position.ID)
	}
	query += " ORDER BY rank ASC,stamp DESC,id ASC LIMIT ?"
	args = append(args, limit+1)
	rows, e := d.sql.Query(query, args...)
	if e != nil {
		return out, e
	}
	hasMore := len(rows) > limit
	if hasMore {
		rows = rows[:limit]
	}
	for _, r := range rows {
		var a domain.Article
		name := ""
		ids := []domain.ID{}
		names := []string{}
		followIDs := []domain.ID{}
		followNames := []string{}
		saved := q.SavedOnly
		if q.SavedOnly {
			snapshot, e := decode[domain.SavedArticle](r[0])
			if e != nil {
				return out, e
			}
			a = snapshot.Article
			name = snapshot.SourceName
			names = snapshot.CategoryNames
			followNames = snapshot.FollowNames
		} else {
			a, e = decode[domain.Article](r[0])
			if e != nil {
				return out, e
			}
			name, ids, names, _, e = d.articleMeta(a.ID)
			if e != nil {
				return out, e
			}
			_, e = d.one("SELECT article_id FROM saved WHERE article_id=?", a.ID)
			saved = e == nil
		}
		if !q.SavedOnly {
			var err error
			followIDs, followNames, err = d.followMeta(a.ID)
			if err != nil {
				return out, err
			}
		}
		out.Items = append(out.Items, domain.ArticleRow{ModifiedAt: a.ModifiedAt, DatePrecision: a.DatePrecision, FollowIDs: followIDs, FollowNames: followNames, ID: a.ID, Title: a.Title, URL: a.URL, Excerpt: a.Excerpt, Language: a.Language, SourceName: name, PublishedAt: a.PublishedAt, FirstSeenAt: a.FirstSeenAt, CategoryIDs: ids, CategoryNames: names, ContentKind: a.ContentKind, Saved: saved})
	}
	if hasMore && len(rows) > 0 {
		last := rows[len(rows)-1]
		rank, _ := strconv.Atoi(last[3])
		b, _ := json.Marshal(listCursor{rank, last[2], last[1], queryKey})
		out.NextCursor = base64.RawURLEncoding.EncodeToString(b)
	}
	return out, nil
}
