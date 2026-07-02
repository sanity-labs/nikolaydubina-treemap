package render

import (
	"image/color"
	"strings"
	"unicode"

	treemap "github.com/sanity-labs/nikolaydubina-treemap"
	"github.com/sanity-labs/nikolaydubina-treemap/layout"
)

const (
	defaultFontSize      int     = 12
	fontFamily                   = "Verdana, Arial, sans-serif"
	LayoutSquarify               = "squarify"
	LayoutWide                   = "wide"
	textHeightMultiplier float64 = 1.2
	tooSmallBoxHeight    float64 = 5
	tooSmallBoxWidth     float64 = 5
	textMarginH          float64 = 2
)

// entityToSlash has HTML entities to strings mapping
var entityToSlash = strings.NewReplacer(
	"&sol;", "/",
)

// UIText is spec on how to render text.
type UIText struct {
	Text     string
	X        float64
	Y        float64
	H        float64
	W        float64
	Scale    float64
	FontSize int
	Accent   int
	Color    color.Color
}

// UIBox is spec on how to render a box. Could be Root.
type UIBox struct {
	Title       *UIText
	X           float64
	Y           float64
	W           float64
	H           float64
	Children    []UIBox
	IsInvisible bool
	IsRoot      bool
	Color       color.Color
	BorderColor color.Color
}

func (f UIBox) IsEmpty() bool {
	return f.W == 0 || f.H == 0
}

type Colorer interface {
	ColorBox(tree treemap.Tree, node string) color.Color
	ColorText(tree treemap.Tree, node string) color.Color
}

type UITreeMapBuilder struct {
	Colorer     Colorer
	BorderColor color.Color
	FontSize    int
	Layout      string
	ForceText   bool
}

func (s UITreeMapBuilder) NewUITreeMap(tree treemap.Tree, w, h, margin, padding, paddingRoot float64) UIBox {
	t := UIBox{
		X:           0 + paddingRoot,
		Y:           0 + paddingRoot,
		W:           w - (2 * paddingRoot),
		H:           h - (2 * paddingRoot),
		IsInvisible: true,
		IsRoot:      true,
	}

	t.Children = []UIBox{
		s.NewUIBox(tree.Root, tree, t.X, t.Y, t.W, t.H, margin, padding),
	}

	return t
}

func (s UITreeMapBuilder) NewUIBox(node string, tree treemap.Tree, x, y, w, h, margin float64, padding float64) UIBox {
	if (w <= (2 * padding)) || (h <= (2 * padding)) || w < tooSmallBoxWidth || h < tooSmallBoxHeight {
		// too small, do not render
		return UIBox{}
	}

	t := UIBox{
		X:           x + margin,
		Y:           y + margin,
		W:           w - (2 * margin),
		H:           h - (2 * margin),
		Color:       s.Colorer.ColorBox(tree, node),
		BorderColor: s.BorderColor,
	}

	var titleHeight float64
	if title := entityToSlash.Replace(tree.Nodes[node].Name); title != "" && title != "some-secret-string" {
		// fit text
		// margin here and padding to account for children
		w := t.W - (2 * padding) - (2 * margin)
		h := t.H - (2 * padding) - (2 * margin) - (2 * textMarginH)
		fontSize := s.fontSize()
		wrappedTitle, th := fitText(title, fontSize, w)
		if s.ForceText && wrappedTitle == "" {
			wrappedTitle = title
			th = textHeight(title, float64(fontSize))
		}
		if wrappedTitle != "" && th > 0 && (th < h || s.ForceText) {
			titleHeight = th
			if th >= h {
				titleHeight = 0
			}
			// if enough space for text, then add
			t.Title = &UIText{
				Text:     wrappedTitle,
				X:        t.X + padding + margin,
				Y:        t.Y + padding + textMarginH,
				W:        w,
				H:        titleHeight,
				Scale:    1,
				FontSize: fontSize,
				Accent:   pathPrefixLength(wrappedTitle),
				Color:    s.Colorer.ColorText(tree, node),
			}
		}
	}

	if len(tree.To[node]) == 0 {
		return t
	}

	areas := make([]float64, 0, len(tree.To[node]))
	for _, toPath := range tree.To[node] {
		areas = append(areas, nodeSize(tree, toPath))
	}

	childrenContainer := layout.Box{
		X: t.X + padding,
		Y: t.Y + padding + titleHeight + (2 * textMarginH),
		W: t.W - (2 * padding),
		H: t.H - (2 * padding) - titleHeight - (2 * textMarginH),
	}
	boxes := layout.Squarify(childrenContainer, areas)
	if s.layout() == LayoutWide {
		boxes = layout.SquarifyWide(childrenContainer, areas)
	}

	for i, toPath := range tree.To[node] {
		if boxes[i] == layout.NilBox {
			continue
		}
		box := s.NewUIBox(
			toPath,
			tree,
			boxes[i].X,
			boxes[i].Y,
			boxes[i].W,
			boxes[i].H,
			margin,
			padding,
		)
		if box.IsEmpty() {
			continue
		}
		t.Children = append(t.Children, box)
	}

	return t
}

func (s UITreeMapBuilder) fontSize() int {
	if s.FontSize > 0 {
		return s.FontSize
	}
	return defaultFontSize
}

func (s UITreeMapBuilder) layout() string {
	if s.Layout != "" {
		return s.Layout
	}
	return LayoutSquarify
}

func nodeSize(tree treemap.Tree, node string) float64 {
	if n, ok := tree.Nodes[node]; ok {
		return n.Size
	}
	var s float64
	for _, child := range tree.To[node] {
		s += nodeSize(tree, child)
	}
	return s
}

func fitText(text string, fontSize int, W float64) (wrapped string, h float64) {
	lines := wrapText(text, fontSize, W)
	if len(lines) == 0 {
		return "", 0
	}

	return strings.Join(lines, "\n"), float64(len(lines)) * textHeight(text, float64(fontSize))
}

func pathPrefixLength(text string) int {
	idx := strings.LastIndex(text, "/")
	if idx < 0 {
		return 0
	}

	return len([]rune(text[:idx+1]))
}

func wrapText(text string, fontSize int, W float64) []string {
	if W < textWidth("a", float64(fontSize)) {
		return nil
	}

	var lines []string
	var line string
	for _, word := range strings.Fields(text) {
		for textWidth(word, float64(fontSize)) > W {
			if line != "" {
				lines = append(lines, line)
				line = ""
			}

			prefix, rest := splitWord(word, fontSize, W)
			if prefix == "" {
				return lines
			}
			lines = append(lines, prefix)
			word = rest
		}

		if word == "" {
			continue
		}

		candidate := word
		if line != "" {
			candidate = line + " " + word
		}

		if textWidth(candidate, float64(fontSize)) <= W {
			line = candidate
			continue
		}

		lines = append(lines, line)
		line = word
	}

	if line != "" {
		lines = append(lines, line)
	}

	return lines
}

func splitWord(word string, fontSize int, W float64) (prefix string, rest string) {
	var runes []rune
	breakAt := 0
	for _, r := range word {
		candidate := string(append(runes, r))
		if textWidth(candidate, float64(fontSize)) > W {
			if breakAt > 0 {
				wordRunes := []rune(word)
				return string(wordRunes[:breakAt]), string(wordRunes[breakAt:])
			}
			return string(runes), string([]rune(word)[len(runes):])
		}
		runes = append(runes, r)
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			breakAt = len(runes)
		}
	}

	return word, ""
}

func textWidth(text string, fontSize float64) float64 {
	var em float64
	for _, r := range text {
		em += runeWidth(r)
	}
	return fontSize * em
}

func runeWidth(r rune) float64 {
	switch {
	case r == ' ':
		return 0.35
	case r == 'i' || r == 'j' || r == 'l' || r == 'I' || r == '|' || r == '!' || r == '.' || r == ',' || r == ':' || r == ';' || r == '\'' || r == '`':
		return 0.32
	case r == 'f' || r == 't' || r == 'r' || r == '(' || r == ')' || r == '[' || r == ']' || r == '{' || r == '}':
		return 0.45
	case r >= '0' && r <= '9':
		return 0.64
	case r == 'm' || r == 'w' || r == 'M' || r == 'W' || r == '@':
		return 0.95
	case r >= 'A' && r <= 'Z':
		return 0.72
	case r >= 'a' && r <= 'z':
		return 0.58
	case r == '/' || r == '\\' || r == '-' || r == '_':
		return 0.5
	}

	return 0.8
}

func textHeight(text string, fontSize float64) float64 {
	return fontSize * textHeightMultiplier
}
