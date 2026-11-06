package sources

import (
	"context"
	"fmt"
	"io"
	"mi-noticiero/internal/domain"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func NewHTTPClient() *http.Client {
	return &http.Client{Timeout: 20 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) > 3 {
			return fmt.Errorf("demasiadas redirecciones")
		}
		_, err := domain.CanonicalURL(req.URL.String())
		return err
	}}
}
func DownloadAt(ctx context.Context, c *http.Client, raw string, v domain.Validators, limit int64) ([]byte, domain.Validators, bool, string, error) {
	if _, err := domain.CanonicalURL(raw); err != nil {
		return nil, v, false, raw, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return nil, v, false, raw, err
	}
	req.Header.Set("User-Agent", "MiNoticiero/0.1 (personal news reader)")
	req.Header.Set("Accept", "application/atom+xml, application/rss+xml, application/feed+json, application/json, text/html;q=0.7, */*;q=0.3")
	if v.ETag != "" {
		req.Header.Set("If-None-Match", v.ETag)
	}
	if v.LastModified != "" {
		req.Header.Set("If-Modified-Since", v.LastModified)
	}
	resp, err := c.Do(req)
	if err != nil {
		return nil, v, false, raw, &FetchError{Code: "network", Err: err}
	}
	defer resp.Body.Close()
	if resp.Request != nil && resp.Request.URL != nil {
		raw = resp.Request.URL.String()
	}
	if x := resp.Header.Get("ETag"); x != "" {
		v.ETag = x
	}
	if x := resp.Header.Get("Last-Modified"); x != "" {
		v.LastModified = x
	}
	if resp.StatusCode == 304 {
		return nil, v, true, raw, nil
	}
	if resp.StatusCode != 200 {
		wait := time.Duration(0)
		if n, err := strconv.Atoi(resp.Header.Get("Retry-After")); err == nil {
			wait = time.Duration(n) * time.Second
		} else if d, err := http.ParseTime(resp.Header.Get("Retry-After")); err == nil {
			wait = time.Until(d)
		}
		return nil, v, false, raw, &FetchError{Code: fmt.Sprintf("http_%d", resp.StatusCode), RetryAfter: wait}
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, v, false, raw, err
	}
	if int64(len(b)) > limit {
		return nil, v, false, raw, &FetchError{Code: "too_large"}
	}
	if strings.TrimSpace(string(b)) == "" {
		return nil, v, false, raw, &FetchError{Code: "empty"}
	}
	return b, v, false, raw, nil
}

func Download(ctx context.Context, c *http.Client, raw string, v domain.Validators, limit int64) ([]byte, domain.Validators, bool, error) {
	b, val, n, _, err := DownloadAt(ctx, c, raw, v, limit)
	return b, val, n, err
}
