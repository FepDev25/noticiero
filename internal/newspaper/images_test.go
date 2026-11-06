package newspaper

import (
	"encoding/binary"
	"testing"
)

func TestWebPDimensionsAllHeaderVariants(t *testing.T) {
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
		w, h := webpSize(b)
		if w != 800 || h != 450 {
			t.Fatalf("%s %dx%d", kind, w, h)
		}
	}
	for _, b := range [][]byte{nil, make([]byte, 30), []byte("RIFFabcdWEBPVP8X")} {
		if w, h := webpSize(b); w != 0 || h != 0 {
			t.Fatal(w, h)
		}
	}
}
