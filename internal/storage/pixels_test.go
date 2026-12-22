package storage

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/png"
	"testing"
)

// pngHeader is the start of a PNG claiming w×h pixels: a valid signature and IHDR chunk with no
// picture data behind it, which is all a "decompression bomb" needs to get a decoder to allocate.
func pngHeader(w, h uint32) []byte {
	var b bytes.Buffer
	b.WriteString("\x89PNG\r\n\x1a\n")
	ihdr := make([]byte, 13)
	binary.BigEndian.PutUint32(ihdr[0:], w)
	binary.BigEndian.PutUint32(ihdr[4:], h)
	ihdr[8], ihdr[9] = 8, 6 // 8-bit RGBA
	binary.Write(&b, binary.BigEndian, uint32(len(ihdr)))
	chunk := append([]byte("IHDR"), ihdr...)
	b.Write(chunk)
	binary.Write(&b, binary.BigEndian, crc32.ChecksumIEEE(chunk))
	return b.Bytes()
}

func TestCheckPixels(t *testing.T) {
	var small bytes.Buffer
	png.Encode(&small, image.NewRGBA(image.Rect(0, 0, 40, 30)))
	if err := CheckPixels(small.Bytes()); err != nil {
		t.Fatalf("a 40×30 picture refused: %v", err)
	}
	for _, c := range []struct{ w, h uint32 }{{20000, 20000}, {13000, 1}, {7000, 7000}} {
		if err := CheckPixels(pngHeader(c.w, c.h)); err != ErrTooLarge {
			t.Errorf("%d×%d: got %v, want ErrTooLarge", c.w, c.h, err)
		}
	}
	if err := CheckPixels(pngHeader(6000, 4000)); err != nil { // a 24 MP phone photo
		t.Errorf("6000×4000 refused: %v", err)
	}
	if err := CheckPixels([]byte("not a picture")); err != ErrNotImage {
		t.Errorf("garbage: got %v, want ErrNotImage", err)
	}
}
