package processor

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"math"
	"testing"
)

func TestStandardProcessor(t *testing.T) {
	proc := NewStandardProcessor()

	t.Run("empty payload returns error", func(t *testing.T) {
		_, err := proc.Process(nil)
		if err == nil {
			t.Errorf("esperaba error para payload vacío")
		}
	})

	t.Run("non-image payload returns unsupported MIME error", func(t *testing.T) {
		_, err := proc.Process([]byte("hello world plain text"))
		if err == nil {
			t.Errorf("esperaba error para texto plano")
		}
	})

	t.Run("valid PNG is processed and re-encoded", func(t *testing.T) {
		img := image.NewRGBA(image.Rect(0, 0, 20, 20))
		img.Set(0, 0, color.RGBA{R: 255, G: 0, B: 0, A: 255})
		var buf bytes.Buffer
		_ = png.Encode(&buf, img)

		processed, err := proc.Process(buf.Bytes())
		if err != nil {
			t.Fatalf("error procesando PNG válido: %v", err)
		}
		if processed.Extension != "png" {
			t.Errorf("extensión esperada 'png', obtuvo %s", processed.Extension)
		}
		if processed.MIMEType != "image/png" {
			t.Errorf("MIME esperado 'image/png', obtuvo %s", processed.MIMEType)
		}
		if len(processed.Data) == 0 {
			t.Errorf("los bytes procesados no deben estar vacíos")
		}

		// Debe poder decodificarse nuevamente
		_, err = png.Decode(bytes.NewReader(processed.Data))
		if err != nil {
			t.Errorf("la imagen re-codificada no es PNG válido: %v", err)
		}
	})

	t.Run("valid JPEG is processed and re-encoded", func(t *testing.T) {
		img := image.NewRGBA(image.Rect(0, 0, 20, 20))
		img.Set(0, 0, color.RGBA{R: 0, G: 255, B: 0, A: 255})
		var buf bytes.Buffer
		_ = jpeg.Encode(&buf, img, &jpeg.Options{Quality: 80})

		processed, err := proc.Process(buf.Bytes())
		if err != nil {
			t.Fatalf("error procesando JPEG válido: %v", err)
		}
		if processed.Extension != "jpg" {
			t.Errorf("extensión esperada 'jpg', obtuvo %s", processed.Extension)
		}
		if processed.MIMEType != "image/jpeg" {
			t.Errorf("MIME esperado 'image/jpeg', obtuvo %s", processed.MIMEType)
		}
		if len(processed.Data) == 0 {
			t.Errorf("los bytes procesados no deben estar vacíos")
		}

		// Debe poder decodificarse nuevamente
		_, err = jpeg.Decode(bytes.NewReader(processed.Data))
		if err != nil {
			t.Errorf("la imagen re-codificada no es JPEG válido: %v", err)
		}
	})
}

func encodeTestPNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	img.Set(0, 0, color.RGBA{R: 12, G: 34, B: 56, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("failed encoding test PNG: %v", err)
	}
	return buf.Bytes()
}

func TestProcessWithCategorySixteenByNine(t *testing.T) {
	proc := NewStandardProcessor()

	t.Run("portrait 600x1200 sense is center-cropped to 16:9 without upscaling", func(t *testing.T) {
		raw := encodeTestPNG(t, 600, 1200)
		processed, err := proc.ProcessWithCategory(raw, "sense")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		b := processed.Image.Bounds()
		if b.Dx() > 800 || b.Dy() > 450 {
			t.Fatalf("expected dimensions <= 800x450, got %dx%d", b.Dx(), b.Dy())
		}
		ratio := float64(b.Dx()) / float64(b.Dy())
		if math.Abs(ratio-(16.0/9.0)) >= 0.02 {
			t.Fatalf("expected 16:9 aspect ratio, got %dx%d (ratio %.4f)", b.Dx(), b.Dy(), ratio)
		}
	})

	t.Run("portrait 600x1200 word is center-cropped to 16:9", func(t *testing.T) {
		raw := encodeTestPNG(t, 600, 1200)
		processed, err := proc.ProcessWithCategory(raw, "word")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		b := processed.Image.Bounds()
		ratio := float64(b.Dx()) / float64(b.Dy())
		if math.Abs(ratio-(16.0/9.0)) >= 0.02 {
			t.Fatalf("expected 16:9 aspect ratio, got %dx%d (ratio %.4f)", b.Dx(), b.Dy(), ratio)
		}
	})

	t.Run("landscape 1600x1200 sense outputs exact 800x450", func(t *testing.T) {
		raw := encodeTestPNG(t, 1600, 1200)
		processed, err := proc.ProcessWithCategory(raw, "sense")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		b := processed.Image.Bounds()
		if b.Dx() != 800 || b.Dy() != 450 {
			t.Fatalf("expected exact 800x450, got %dx%d", b.Dx(), b.Dy())
		}
	})

	t.Run("portrait 600x1200 credentials preserves portrait aspect ratio", func(t *testing.T) {
		raw := encodeTestPNG(t, 600, 1200)
		processed, err := proc.ProcessWithCategory(raw, "credentials")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		b := processed.Image.Bounds()
		if b.Dx() != 400 || b.Dy() != 800 {
			t.Fatalf("expected portrait 400x800, got %dx%d", b.Dx(), b.Dy())
		}
	})
}
