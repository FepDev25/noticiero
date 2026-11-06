package newspaper

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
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

// WebP dimensions are read from its bounded RIFF header; no image decoder or
// browser is used to process scripts, SVG, HTML or arbitrary remote resources.
func webpSize(b []byte) (int, int) {
	if len(b) < 30 || string(b[:4]) != "RIFF" || string(b[8:12]) != "WEBP" {
		return 0, 0
	}
	switch string(b[12:16]) {
	case "VP8X":
		return 1 + int(b[24]) + int(b[25])<<8 + int(b[26])<<16, 1 + int(b[27]) + int(b[28])<<8 + int(b[29])<<16
	case "VP8 ":
		if b[23] != 0x9d || b[24] != 0x01 || b[25] != 0x2a {
			return 0, 0
		}
		return int(binary.LittleEndian.Uint16(b[26:28]) & 0x3fff), int(binary.LittleEndian.Uint16(b[28:30]) & 0x3fff)
	case "VP8L":
		if b[20] != 0x2f {
			return 0, 0
		}
		v := binary.LittleEndian.Uint32(b[21:25])
		return int(v&0x3fff) + 1, int(v>>14&0x3fff) + 1
	}
	return 0, 0
}
func downloadImage(ctx context.Context, c *http.Client, raw string) (domain.NewspaperImage, error) {
	b, final, e := download(ctx, c, raw, "image", 3<<20)
	if e != nil {
		return domain.NewspaperImage{}, e
	}
	mime := http.DetectContentType(b)
	width, height := 0, 0
	if mime == "image/webp" {
		width, height = webpSize(b)
	} else if mime == "image/jpeg" || mime == "image/png" || mime == "image/gif" {
		cfg, _, e := image.DecodeConfig(bytes.NewReader(b))
		if e != nil {
			return domain.NewspaperImage{}, e
		}
		width, height = cfg.Width, cfg.Height
	} else {
		return domain.NewspaperImage{}, errors.New("la respuesta no es una fotografía raster")
	}
	if width < 640 || height < 200 || width > 12000 || height > 12000 || int64(width)*int64(height) > 40000000 {
		return domain.NewspaperImage{}, errors.New("dimensiones de fotografía no aptas")
	}
	return domain.NewspaperImage{Key: fmt.Sprintf("%x", sha256.Sum256(b)), Width: width, Height: height, SourceURL: final, DataURL: "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(b)}, nil
}
