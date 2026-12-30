package diagram

import "strings"

// NodeItem is a node of a flowchart: an id that links name, a label and a
// shape.
type NodeItem struct {
	id    string
	label string
	shape shape
}

func (node *NodeItem) writeDot(source *strings.Builder, _ string) {
	source.WriteString("  " + dotQuoted(node.id) + " [label=" + dotQuoted(node.label) + node.shape.dot + "]\n")
}

// Node is a node with an id, which links name, and the label it shows. It
// is a box unless given another shape.
func Node(id, label string) *NodeItem {
	return &NodeItem{id: id, label: label, shape: shapeBox}
}

// Round draws the node as a box with rounded corners.
func (node *NodeItem) Round() *NodeItem { return node.drawn(shapeRound) }

// Stadium draws the node as a pill, for a start or an end.
func (node *NodeItem) Stadium() *NodeItem { return node.drawn(shapeStadium) }

// Circle draws the node as a circle.
func (node *NodeItem) Circle() *NodeItem { return node.drawn(shapeCircle) }

// Diamond draws the node as a diamond, for a decision.
func (node *NodeItem) Diamond() *NodeItem { return node.drawn(shapeDiamond) }

// Hexagon draws the node as a hexagon, for a step that prepares.
func (node *NodeItem) Hexagon() *NodeItem { return node.drawn(shapeHexagon) }

// Database draws the node as a cylinder, for stored data.
func (node *NodeItem) Database() *NodeItem { return node.drawn(shapeDatabase) }

// Subroutine draws the node as a box with doubled sides, for a step
// described elsewhere.
func (node *NodeItem) Subroutine() *NodeItem { return node.drawn(shapeSubroutine) }

// Slanted draws the node as a parallelogram, for input or output.
func (node *NodeItem) Slanted() *NodeItem { return node.drawn(shapeSlanted) }

func (node *NodeItem) drawn(outline shape) *NodeItem {
	node.shape = outline
	return node
}

func (node *NodeItem) writeMermaid(source *strings.Builder) {
	source.WriteString("  " + identifier(node.id) + node.shape.open + quoted(node.label) + node.shape.close + "\n")
}

// identifier keeps the letters, digits and underscores of an id, so an id
// cannot break the source it is written into.
func identifier(id string) string {
	kept := strings.Map(func(r rune) rune {
		if r == '_' || r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' {
			return r
		}
		return '_'
	}, id)
	if kept == "" || kept[0] >= '0' && kept[0] <= '9' {
		kept = "node_" + kept
	}
	return kept
}

// quoted writes a label in quotes, with its own quotes and line breaks
// written so Mermaid shows them as text.
func quoted(label string) string {
	label = strings.NewReplacer(`"`, "#quot;", "\n", "<br>").Replace(label)
	return `"` + label + `"`
}
