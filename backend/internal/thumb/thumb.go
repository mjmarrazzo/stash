package thumb

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"math"

	"github.com/mjmarrazzo/stash/backend/internal/domain"
)

type Generator struct{}

func (Generator) Generate(ctx context.Context, _ string, mimeType string, data []byte, maxDimension int) ([]byte, string, error) {
	if err := ctx.Err(); err != nil {
		return nil, "", err
	}
	if !domain.ShouldGenerateThumbnail(mimeType) {
		return nil, "", fmt.Errorf("unsupported thumbnail mime type: %s", mimeType)
	}
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, "", err
	}
	if maxDimension <= 0 {
		maxDimension = 512
	}
	dst := resizeNearest(src, maxDimension)
	var out bytes.Buffer
	if err := png.Encode(&out, dst); err != nil {
		return nil, "", err
	}
	return out.Bytes(), "image/png", nil
}

func resizeNearest(src image.Image, maxDimension int) image.Image {
	bounds := src.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()
	if width <= 0 || height <= 0 {
		return image.NewRGBA(image.Rect(0, 0, 1, 1))
	}
	if width <= maxDimension && height <= maxDimension {
		return copyImage(src)
	}
	scale := math.Min(float64(maxDimension)/float64(width), float64(maxDimension)/float64(height))
	newWidth := max(1, int(math.Round(float64(width)*scale)))
	newHeight := max(1, int(math.Round(float64(height)*scale)))
	dst := image.NewRGBA(image.Rect(0, 0, newWidth, newHeight))
	for y := 0; y < newHeight; y++ {
		sy := bounds.Min.Y + int(float64(y)*float64(height)/float64(newHeight))
		for x := 0; x < newWidth; x++ {
			sx := bounds.Min.X + int(float64(x)*float64(width)/float64(newWidth))
			dst.Set(x, y, src.At(sx, sy))
		}
	}
	return dst
}

func copyImage(src image.Image) image.Image {
	bounds := src.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
	for y := 0; y < bounds.Dy(); y++ {
		for x := 0; x < bounds.Dx(); x++ {
			dst.Set(x, y, normalize(src.At(bounds.Min.X+x, bounds.Min.Y+y)))
		}
	}
	return dst
}

func normalize(c color.Color) color.Color {
	return c
}
