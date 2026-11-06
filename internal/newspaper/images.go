package newspaper

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	_ "golang.org/x/image/webp"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"mi-noticiero/internal/domain"
	"net/http"
	"time"
)

func download(ctx context.Context, client *http.Client, raw, kind string, limit int64) ([]byte, string, error) {
	if e := safeURL(raw, kind); e != nil {
		return nil, "", e
	}
	c := *client
	c.Timeout = 12 * time.Second
	c.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) > 3 {
			return errors.New("demasiadas redirecciones")
		}
		return safeURL(req.URL.String(), kind)
	}
	req, e := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if e != nil {
		return nil, "", e
	}
	req.Header.Set("User-Agent", "MiNoticiero/0.1 (personal newspaper reader)")
	if kind == "image" {
		req.Header.Set("Accept", "image/jpeg,image/png,image/webp")
	} else {
		req.Header.Set("Accept", "text/html")
	}
	resp, e := c.Do(req)
	if e != nil {
		return nil, "", e
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("respuesta HTTP %d", resp.StatusCode)
	}
	final := raw
	if resp.Request != nil && resp.Request.URL != nil {
		final = resp.Request.URL.String()
	}
	if e = safeURL(final, kind); e != nil {
		return nil, "", e
	}
	b, e := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if e != nil {
		return nil, "", e
	}
	if len(b) == 0 || int64(len(b)) > limit {
		return nil, "", errors.New("respuesta vacía o demasiado grande")
	}
	return b, final, nil
}

func downloadImage(ctx context.Context, c *http.Client, raw string) (domain.NewspaperImage, error) {
	b, final, e := download(ctx, c, raw, "image", 3<<20)
	if e != nil {
		return domain.NewspaperImage{}, e
	}
	mime := http.DetectContentType(b)
	if mime != "image/webp" && mime != "image/jpeg" && mime != "image/png" && mime != "image/gif" {
		return domain.NewspaperImage{}, errors.New("la respuesta no es una fotografía raster")
	}
	cfg, _, e := image.DecodeConfig(bytes.NewReader(b))
	if e != nil {
		return domain.NewspaperImage{}, e
	}
	width, height := cfg.Width, cfg.Height
	if width < 640 || height < 200 || width > 12000 || height > 12000 || int64(width)*int64(height) > 16000000 {
		return domain.NewspaperImage{}, errors.New("dimensiones de fotografía no aptas")
	}
	if e = ctx.Err(); e != nil {
		return domain.NewspaperImage{}, e
	}
	decoded, _, e := image.Decode(bytes.NewReader(b))
	if e != nil {
		return domain.NewspaperImage{}, errors.New("fotografía truncada o no decodificable")
	}
	if decoded.Bounds().Dx() != width || decoded.Bounds().Dy() != height {
		return domain.NewspaperImage{}, errors.New("dimensiones de fotografía inconsistentes")
	}
	if e = ctx.Err(); e != nil {
		return domain.NewspaperImage{}, e
	}
	return domain.NewspaperImage{Key: fmt.Sprintf("%x", sha256.Sum256(b)), Width: width, Height: height, SourceURL: final, DataURL: "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(b)}, nil
}
