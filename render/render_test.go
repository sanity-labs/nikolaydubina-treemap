package render

import (
	"image/color"
	"math"
	"strings"
	"testing"

	treemap "github.com/sanity-labs/nikolaydubina-treemap"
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

func TestFitTextPrefersSplittingAfterNonLetters(t *testing.T) {
	text, _ := fitText("alpha-beta", 10, 45)
	if text != "alpha-\nbeta" {
		t.Fatalf("wrong wrapped text: %q", text)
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

func TestTextSVGAccentsPathPrefix(t *testing.T) {
	svg := TextSVG(&UIText{Text: "foo/bar", FontSize: 12, Accent: 4, Color: color.Black})

	if !strings.Contains(svg, `fill="rgb(75, 85, 99)">foo/</tspan><tspan>bar</tspan>`) {
		t.Fatalf("path prefix is not accented: %s", svg)
	}
	if strings.Contains(svg, `font-weight`) {
		t.Fatalf("path prefix should not use font weight: %s", svg)
	}
}

func TestTextSVGAccentsWrappedPathPrefix(t *testing.T) {
	svg := TextSVG(&UIText{Text: "foo/\nbar/baz", FontSize: 12, Accent: 9, Color: color.Black})

	if !strings.Contains(svg, `fill="rgb(75, 85, 99)">foo/</tspan>`) {
		t.Fatalf("first prefix line is not accented: %s", svg)
	}
	if !strings.Contains(svg, `fill="rgb(75, 85, 99)">bar/</tspan><tspan>baz</tspan>`) {
		t.Fatalf("second prefix line is not accented correctly: %s", svg)
	}
}

func TestPathPrefixLength(t *testing.T) {
	if got := pathPrefixLength("foo/bar"); got != 4 {
		t.Fatalf("wrong prefix length: %d", got)
	}
	if got := pathPrefixLength("foo/bar/baz"); got != 8 {
		t.Fatalf("wrong prefix length: %d", got)
	}
	if got := pathPrefixLength("foo/\nbar/baz"); got != 9 {
		t.Fatalf("wrong prefix length: %d", got)
	}
	if got := pathPrefixLength("foo"); got != 0 {
		t.Fatalf("wrong prefix length: %d", got)
	}
}

func TestNewUIBoxSkipsTextThatDoesNotFit(t *testing.T) {
	box := UITreeMapBuilder{Colorer: NoneColorer{}}.NewUIBox("root", tinyTree(), 0, 0, 20, 20, 0, 0)
	if box.Title != nil {
		t.Fatalf("expected title to be skipped, got %#v", box.Title)
	}
}

func TestNewUIBoxForceTextKeepsTextThatDoesNotFit(t *testing.T) {
	box := UITreeMapBuilder{Colorer: NoneColorer{}, ForceText: true}.NewUIBox("root", tinyTree(), 0, 0, 20, 20, 0, 0)
	if box.Title == nil {
		t.Fatal("expected forced title")
	}
	if !strings.Contains(box.Title.Text, "VeryLongTitle") && !strings.Contains(box.Title.Text, "\n") {
		t.Fatalf("wrong forced title text: %q", box.Title.Text)
	}
}

func TestNewUIBoxForceTextFallsBackWhenTooNarrowToWrap(t *testing.T) {
	box := UITreeMapBuilder{Colorer: NoneColorer{}, ForceText: true}.NewUIBox("root", tinyTree(), 0, 0, 5, 20, 0, 0)
	if box.Title == nil {
		t.Fatal("expected forced title")
	}
	if box.Title.Text != "VeryLongTitle" {
		t.Fatalf("wrong fallback title text: %q", box.Title.Text)
	}
}

func tinyTree() treemap.Tree {
	return treemap.Tree{
		Root: "root",
		Nodes: map[string]treemap.Node{
			"root": {Path: "root", Name: "VeryLongTitle", Size: 1},
		},
		To: map[string][]string{},
	}
}
