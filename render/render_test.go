package render

import (
	"image/color"
	"math"
	"strings"
	"testing"
)

func TestTextWidth(t *testing.T) {
	tests := []struct {
		text     string
		expWidth float64
	}{
		{
			text:     "abc",
			expWidth: 2.175,
		},
		{
			text:     "♠♧♡",
			expWidth: 3.0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.text, func(t *testing.T) {
			if w := textWidth(tc.text, 1.25); math.Abs(tc.expWidth-w) > 0.0001 {
				t.Errorf("wrong text width: exp(%f) != got(%f)", tc.expWidth, w)
			}
		})
	}
}

func TestFitTextWrapsInsteadOfScaling(t *testing.T) {
	text, h := fitText("aa bb cc", 10, 35)
	if text != "aa bb\ncc" {
		t.Fatalf("wrong wrapped text: %q", text)
	}

	if exp := 24.0; math.Abs(exp-h) > 0.0001 {
		t.Fatalf("wrong wrapped text height: exp(%f) != got(%f)", exp, h)
	}
}

func TestFitTextSplitsLongWords(t *testing.T) {
	text, h := fitText("abcdef", 10, 28)
	if text != "abcd\nef" {
		t.Fatalf("wrong wrapped text: %q", text)
	}

	if exp := 24.0; math.Abs(exp-h) > 0.0001 {
		t.Fatalf("wrong wrapped text height: exp(%f) != got(%f)", exp, h)
	}
}

func TestTextSVGUsesTextFontSize(t *testing.T) {
	svg := TextSVG(&UIText{Text: "a\nb", FontSize: 18, Color: color.Black})

	if !strings.Contains(svg, "font-family: "+fontFamily) {
		t.Fatalf("font family missing from SVG: %s", svg)
	}
	if !strings.Contains(svg, "font-size: 18px") {
		t.Fatalf("font size missing from SVG: %s", svg)
	}
	if !strings.Contains(svg, `dy="21.600000"`) {
		t.Fatalf("line height does not use text font size: %s", svg)
	}
}
