package sprite

import (
	"image"
	"image/color"
	"testing"
)

func TestQuitarFondo(t *testing.T) {
	// Fondo blanco, un anillo negro y su interior también blanco.
	img := image.NewRGBA(image.Rect(0, 0, 40, 40))
	for y := 0; y < 40; y++ {
		for x := 0; x < 40; x++ {
			c := color.RGBA{255, 255, 255, 255}
			if x >= 10 && x < 30 && y >= 10 && y < 30 && (x < 12 || x >= 28 || y < 12 || y >= 28) {
				c = color.RGBA{0, 0, 0, 255}
			}
			img.Set(x, y, c)
		}
	}
	out := QuitarFondo(img, 20)
	if out.Bounds().Dx() > 28 || out.Bounds().Dx() < 20 {
		t.Fatalf("recorte inesperado: %v", out.Bounds())
	}
	if a := out.NRGBAAt(20, 20).A; a != 255 {
		t.Fatalf("el blanco interior debe conservarse, alfa %d", a)
	}
	if a := out.NRGBAAt(out.Bounds().Min.X, out.Bounds().Min.Y).A; a != 0 {
		t.Fatalf("la esquina debe ser transparente, alfa %d", a)
	}
}
