package safety

import (
	"context"
	"errors"
	"image"
	"image/color"
	"math"
)

// SafetyValidator define la estrategia para evaluar si una imagen es apta para la plataforma.
type SafetyValidator interface {
	Validate(ctx context.Context, img image.Image) (safe bool, reason string, err error)
}

// HeuristicSkinEntropyValidator implementa SafetyValidator en 100% Go puro.
// Analiza la proporción de tonos de piel en espacios YCbCr y RGB/HSV junto a la entropía de Shannon
// de la luminancia para descartar fotos con alto contenido NSFW sin falsos positivos en íconos o fondos planos.
type HeuristicSkinEntropyValidator struct{}

// NewHeuristicSkinEntropyValidator crea una nueva instancia del validador heurístico.
func NewHeuristicSkinEntropyValidator() *HeuristicSkinEntropyValidator {
	return &HeuristicSkinEntropyValidator{}
}

func (v *HeuristicSkinEntropyValidator) Validate(ctx context.Context, img image.Image) (bool, string, error) {
	if img == nil {
		return false, "imagen inválida", errors.New("la imagen proporcionada es nil")
	}

	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	if w <= 0 || h <= 0 {
		return false, "dimensiones de imagen inválidas", errors.New("dimensiones de imagen vacías o inválidas")
	}

	sampleW, sampleH := min(w, 128), min(h, 128)
	totalPixels := sampleW * sampleH
	if totalPixels == 0 {
		return true, "", nil
	}

	skinPixels, hist := sampleSkinAndLuminance(img, bounds, w, h, sampleW, sampleH)
	entropy := shannonEntropy(hist, totalPixels)
	skinRatio := float64(skinPixels) / float64(totalPixels)

	// Regla de descarte NSFW
	if skinRatio > 0.45 && entropy > 2.5 {
		return false, "imagen rechazada por el filtro de moderación visual (NSFW)", nil
	}

	return true, "", nil
}

func sampleSkinAndLuminance(img image.Image, bounds image.Rectangle, w, h, sampleW, sampleH int) (int, [32]int) {
	skinPixels := 0
	var hist [32]int

	for iy := 0; iy < sampleH; iy++ {
		yCoord := bounds.Min.Y + (iy * h / sampleH)
		for ix := 0; ix < sampleW; ix++ {
			xCoord := bounds.Min.X + (ix * w / sampleW)
			r16, g16, b16, _ := img.At(xCoord, yCoord).RGBA()
			r, g, b := uint8(r16>>8), uint8(g16>>8), uint8(b16>>8)

			y, cb, cr := color.RGBToYCbCr(r, g, b)
			bin := min(int(y)/8, 31)
			hist[bin]++

			if isSkinTone(r, g, b, y, cb, cr) {
				skinPixels++
			}
		}
	}
	return skinPixels, hist
}

func isSkinTone(r, g, b, y, cb, cr uint8) bool {
	ycbcrSkin := y > 40 && cb >= 77 && cb <= 127 && cr >= 133 && cr <= 173
	if !ycbcrSkin {
		return false
	}
	maxVal := max(r, g, b)
	minVal := min(r, g, b)
	diffRG := int(r) - int(g)
	if diffRG < 0 {
		diffRG = -diffRG
	}
	return r > 95 && g > 40 && b > 20 && (int(maxVal)-int(minVal)) > 15 && diffRG > 15 && r > g && r > b
}

func shannonEntropy(hist [32]int, totalPixels int) float64 {
	var entropy float64
	for _, count := range hist {
		if count > 0 {
			p := float64(count) / float64(totalPixels)
			entropy -= p * math.Log2(p)
		}
	}
	return entropy
}
