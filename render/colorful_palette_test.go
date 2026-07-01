package render

import (
	"testing"

	"github.com/lucasb-eyer/go-colorful"
)

func TestGetPaletteBasic(t *testing.T) {
	palette, _ := GetPalette("RdBu")

	expColor := colorful.Color{R: 0.403921568627451, G: 0, B: 0.12156862745098039}
	if palette[0].Col != expColor {
		t.Errorf("exp(%#v) != got(%#v)", expColor, palette[0].Col)
	}
}

func TestGetPaletteViridis(t *testing.T) {
	palette, ok := GetPalette("Viridis")
	if !ok {
		t.Fatal("expected Viridis palette")
	}
	if len(palette) == 0 {
		t.Fatal("expected Viridis colors")
	}
}
