package newspaper

import (
	"bytes"
	"context"
	"encoding/binary"
	"image"
	"image/png"
	"net/http"
	"testing"
)

func TestImagesWithValidHeadersButMissingPixelsAreRejected(t *testing.T) {
	var encoded bytes.Buffer
	if e := png.Encode(&encoded, image.NewRGBA(image.Rect(0, 0, 800, 450))); e != nil {
		t.Fatal(e)
	}
	webp := make([]byte, 30)
	copy(webp, "RIFF")
	copy(webp[8:], "WEBPVP8X")
	webp[24] = 31
	webp[25] = 3
	webp[27] = 193
	webp[28] = 1
	for name, data := range map[string][]byte{"png": encoded.Bytes()[:33], "webp": webp} {
		client := &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) { return response(r, data), nil })}
		if _, e := downloadImage(context.Background(), client, "https://ichef.bbci.co.uk/photo"); e == nil {
			t.Fatal("accepted truncated raster", name)
		}
	}
}

func TestWebPHeadersWithoutPixelsAllVariantsAreRejected(t *testing.T) {
	for _, kind := range []string{"VP8X", "VP8 ", "VP8L"} {
		b := make([]byte, 30)
		copy(b, "RIFF")
		copy(b[8:], "WEBP")
		copy(b[12:], kind)
		switch kind {
		case "VP8X":
			b[24] = 31
			b[25] = 3
			b[27] = 193
			b[28] = 1 // 800x450
		case "VP8 ":
			copy(b[23:], []byte{0x9d, 0x01, 0x2a})
			binary.LittleEndian.PutUint16(b[26:], 800)
			binary.LittleEndian.PutUint16(b[28:], 450)
		case "VP8L":
			b[20] = 0x2f
			binary.LittleEndian.PutUint32(b[21:], 799|(449<<14))
		}
		client := &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) { return response(r, b), nil })}
		if _, e := downloadImage(context.Background(), client, "https://ichef.bbci.co.uk/photo"); e == nil {
			t.Fatal("accepted header without pixels", kind)
		}
	}
}
