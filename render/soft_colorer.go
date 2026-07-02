package render

import (
	"image/color"

	"github.com/lucasb-eyer/go-colorful"
	treemap "github.com/sanity-labs/nikolaydubina-treemap"
)

var softPalette = []colorful.Color{
	colorful.LinearRgb(0.36, 0.55, 0.88),
	colorful.LinearRgb(0.39, 0.72, 0.58),
	colorful.LinearRgb(0.89, 0.57, 0.42),
	colorful.LinearRgb(0.62, 0.48, 0.83),
	colorful.LinearRgb(0.91, 0.72, 0.38),
	colorful.LinearRgb(0.42, 0.72, 0.82),
	colorful.LinearRgb(0.83, 0.46, 0.62),
	colorful.LinearRgb(0.55, 0.65, 0.35),
}

type SoftColorer struct{}

func (s SoftColorer) ColorBox(tree treemap.Tree, node string) color.Color {
	if node == tree.Root {
		return colorful.LinearRgb(0.96, 0.97, 0.98)
	}

	child, depth := topLevelChild(tree, node)
	if child == "" {
		return softPalette[0]
	}

	idx := 0
	for i, c := range tree.To[tree.Root] {
		if c == child {
			idx = i
			break
		}
	}

	base := softPalette[idx%len(softPalette)]
	shade := 0.08 * float64(depth-1)
	if shade > 0.28 {
		shade = 0.28
	}

	return base.BlendHcl(colorful.LinearRgb(1, 1, 1), shade).Clamped()
}

func (s SoftColorer) ColorText(tree treemap.Tree, node string) color.Color {
	boxColor := s.ColorBox(tree, node).(colorful.Color)
	r, g, b := boxColor.LinearRgb()
	if 0.2126*r+0.7152*g+0.0722*b > 0.55 {
		return DarkTextColor
	}
	return LightTextColor
}

func topLevelChild(tree treemap.Tree, node string) (child string, depth int) {
	for _, child := range tree.To[tree.Root] {
		if child == node {
			return child, 1
		}
		if d, ok := containsNode(tree, child, node, 2); ok {
			return child, d
		}
	}
	return "", 0
}

func containsNode(tree treemap.Tree, current string, target string, depth int) (int, bool) {
	for _, child := range tree.To[current] {
		if child == target {
			return depth, true
		}
		if d, ok := containsNode(tree, child, target, depth+1); ok {
			return d, true
		}
	}
	return 0, false
}
