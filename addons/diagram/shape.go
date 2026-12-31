package diagram

// shape is the outline a node is drawn in: the marks Mermaid writes
// around its label, and the attributes Graphviz draws it with.
type shape struct{ open, close, dot string }

// The shapes a node can take.
var (
	shapeBox        = shape{"[", "]", " shape=box"}
	shapeRound      = shape{"(", ")", ` shape=box style="rounded,filled"`}
	shapeStadium    = shape{"([", "])", ` shape=box style="rounded,filled" penwidth=1.5`}
	shapeCircle     = shape{"((", "))", " shape=circle"}
	shapeDiamond    = shape{"{", "}", " shape=diamond"}
	shapeHexagon    = shape{"{{", "}}", " shape=hexagon"}
	shapeDatabase   = shape{"[(", ")]", " shape=cylinder"}
	shapeSubroutine = shape{"[[", "]]", " shape=box peripheries=2"}
	shapeSlanted    = shape{"[/", "/]", " shape=parallelogram"}
)
