package icon

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"os"
	"testing"
)

func TestValidatePictures(t *testing.T) {
	pngRaw := mustPNG(t, 8, 8)
	if media, err := Validate(pngRaw); err != nil || media != "image/png" {
		t.Fatalf("png %s %v", media, err)
	}
	var jpg bytes.Buffer
	if err := jpeg.Encode(&jpg, image.NewNRGBA(image.Rect(0, 0, 4, 4)), nil); err != nil {
		t.Fatal(err)
	}
	if media, err := Validate(jpg.Bytes()); err != nil || media != "image/jpeg" {
		t.Fatalf("jpeg %s %v", media, err)
	}
	var g bytes.Buffer
	pal := color.Palette{color.White, color.Black}
	if err := gif.Encode(&g, image.NewPaletted(image.Rect(0, 0, 2, 2), pal), nil); err != nil {
		t.Fatal(err)
	}
	if media, err := Validate(g.Bytes()); err != nil || media != "image/gif" {
		t.Fatalf("gif %s %v", media, err)
	}
	webp, err := os.ReadFile("testdata/tiny.webp")
	if err != nil {
		t.Fatal(err)
	}
	if media, err := Validate(webp); err != nil || media != "image/webp" {
		t.Fatalf("webp %s %v", media, err)
	}
	ico := icoWithPNG(t, pngRaw, 8, 8)
	if media, err := Validate(ico); err != nil || media != "image/x-icon" {
		t.Fatalf("ico %s %v", media, err)
	}
	zero := icoWithPNG(t, pngRaw, 0, 0)
	if media, err := Validate(zero); err != nil || media != "image/x-icon" {
		t.Fatalf("ico 256 %s %v", media, err)
	}
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><rect width="16" height="16"/></svg>`)
	if media, err := Validate(svg); err != nil || media != "image/svg+xml" {
		t.Fatalf("svg %s %v", media, err)
	}
}

func TestValidateRejects(t *testing.T) {
	if _, err := Validate([]byte("hello")); err == nil {
		t.Fatal("text")
	}
	big := mustPNG(t, 1025, 2)
	if _, err := Validate(big); err != errTooBig {
		t.Fatalf("png side %v", err)
	}
	over := make([]byte, maxIconBytes+1)
	copy(over, mustPNG(t, 1, 1))
	if _, err := Validate(over); err != errTooBig {
		t.Fatalf("bytes %v", err)
	}
	hugePNG := mustPNG(t, 1025, 1)
	ico := icoWithPNG(t, hugePNG, 16, 16)
	if _, err := Validate(ico); err != errTooBig {
		t.Fatalf("embedded png %v", err)
	}
	bad := []string{
		`<svg xmlns="http://www.w3.org/2000/svg"><script>1</script></svg>`,
		`<svg xmlns="http://www.w3.org/2000/svg"><image href="https://evil.example/a.png"/></svg>`,
		`<svg xmlns="http://www.w3.org/2000/svg" onload="alert(1)"></svg>`,
		`<svg xmlns="http://www.w3.org/2000/svg"><rect style="fill:url(#x)"/></svg>`,
		`<!DOCTYPE svg [<!ENTITY x "y">]><svg xmlns="http://www.w3.org/2000/svg"></svg>`,
		`<svg xmlns="http://www.w3.org/2000/svg" width="2000" height="10"></svg>`,
	}
	for _, s := range bad {
		if _, err := Validate([]byte(s)); err == nil {
			t.Fatalf("accepted %s", s)
		}
	}
}

func icoWithPNG(t *testing.T, pngRaw []byte, w, h byte) []byte {
	t.Helper()
	dir := make([]byte, 16)
	dir[0] = w
	dir[1] = h
	binary.LittleEndian.PutUint16(dir[4:6], 1)
	binary.LittleEndian.PutUint16(dir[6:8], 32)
	binary.LittleEndian.PutUint32(dir[8:12], uint32(len(pngRaw)))
	binary.LittleEndian.PutUint32(dir[12:16], 22)
	out := []byte{0, 0, 1, 0, 1, 0}
	out = append(out, dir...)
	return append(out, pngRaw...)
}
