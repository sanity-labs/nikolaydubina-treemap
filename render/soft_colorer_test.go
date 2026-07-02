package render

import (
	"testing"

	treemap "github.com/sanity-labs/nikolaydubina-treemap"
)

func TestSoftColorerColorsSiblingsDifferently(t *testing.T) {
	tree := treemap.Tree{
		Root: "root",
		Nodes: map[string]treemap.Node{
			"root": {Path: "root", Name: "root"},
			"a":    {Path: "a", Name: "a"},
			"b":    {Path: "b", Name: "b"},
		},
		To: map[string][]string{
			"root": {"a", "b"},
		},
	}

	colorer := SoftColorer{}
	if colorer.ColorBox(tree, "a") == colorer.ColorBox(tree, "b") {
		t.Fatal("expected sibling branches to use different colors")
	}
	if colorer.ColorText(tree, "a") == nil {
		t.Fatal("expected readable text color")
	}
}
