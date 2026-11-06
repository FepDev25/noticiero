package sources

import (
	"context"
	"mi-noticiero/internal/domain"
	"time"
)

type ProbeReport struct {
	SourceID          domain.ID  `json:"sourceId"`
	URL               string     `json:"url"`
	CheckedAt         time.Time  `json:"checkedAt"`
	TechnicalOK       bool       `json:"technicalOK"`
	Count             int        `json:"count"`
	BodyCount         int        `json:"bodyCount"`
	LatestPublishedAt *time.Time `json:"latestPublishedAt"`
	Recent            bool       `json:"recent"`
	Error             string     `json:"error,omitempty"`
}

func Probe(ctx context.Context, a Adapter, s domain.Source) (ProbeReport, error) {
	report := ProbeReport{SourceID: s.ID, URL: s.URL, CheckedAt: time.Now().UTC()}
	r, e := a.Fetch(ctx, s, domain.Validators{})
	if e != nil {
		report.Error = e.Error()
		return report, e
	}
	report.TechnicalOK = true
	report.Count = len(r.Entries)
	for _, entry := range r.Entries {
		article := entry.Article
		if article.BodyHTML != "" {
			report.BodyCount++
		}
		if article.PublishedAt != nil && (report.LatestPublishedAt == nil || article.PublishedAt.After(*report.LatestPublishedAt)) {
			report.LatestPublishedAt = article.PublishedAt
		}
	}
	if report.LatestPublishedAt != nil {
		report.Recent = report.LatestPublishedAt.After(report.CheckedAt.Add(-7*24*time.Hour)) && report.LatestPublishedAt.Before(report.CheckedAt.Add(5*time.Minute))
	}
	return report, nil
}
