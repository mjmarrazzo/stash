package thumb

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"testing"
)

func TestGeneratorCreatesBoundedPNGThumbnail(t *testing.T) {
	var src bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 10, 6))
	for y := 0; y < 6; y++ {
		for x := 0; x < 10; x++ {
			img.Set(x, y, color.RGBA{R: 255, A: 255})
		}
	}
	if err := png.Encode(&src, img); err != nil {
		t.Fatalf("Encode() error = %v", err)
	}

	gen := Generator{}
	body, mimeType, err := gen.Generate(context.Background(), "entry1", "image/png", src.Bytes(), 4)
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}
	if mimeType != "image/png" {
		t.Fatalf("mimeType = %q", mimeType)
	}
	got, err := png.Decode(bytes.NewReader(body))
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	if got.Bounds().Dx() > 4 || got.Bounds().Dy() > 4 {
		t.Fatalf("thumbnail bounds = %v", got.Bounds())
	}
}

func TestGeneratorRejectsUnsupportedMIME(t *testing.T) {
	gen := Generator{}
	if _, _, err := gen.Generate(context.Background(), "entry1", "text/plain", []byte("hello"), 4); err == nil {
		t.Fatal("Generate() accepted text/plain")
	}
}
