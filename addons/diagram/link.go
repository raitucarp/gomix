package diagram

import "strings"

// LinkItem is a link from one node of a flowchart to another.
type LinkItem struct {
	from, to string
	text     string
	line     string
}

// dotLines are the DOT attributes of each kind of line.
var dotLines = map[string]string{
	"-->":  "",
	"-.->": " style=dashed",
	"==>":  " penwidth=2.5",
	"---":  " dir=none",
	"<-->": " dir=both",
}

func (link *LinkItem) writeDot(source *strings.Builder, edge string) {
	source.WriteString("  " + dotQuoted(link.from) + " " + edge + " " + dotQuoted(link.to) + " [")
	if link.text != "" {
		source.WriteString("label=" + dotQuoted(link.text))
	}
	source.WriteString(dotLines[link.line] + "]\n")
}

// Link draws an arrow from the node with one id to the node with another.
func Link(from, to string) *LinkItem {
	return &LinkItem{from: from, to: to, line: "-->"}
}

// Text writes a label on the link.
func (link *LinkItem) Text(text string) *LinkItem {
	link.text = text
	return link
}

// Dotted draws the link as a dotted arrow, for something optional.
func (link *LinkItem) Dotted() *LinkItem { return link.drawn("-.->") }

// Thick draws the link as a thick arrow, for the main path.
func (link *LinkItem) Thick() *LinkItem { return link.drawn("==>") }

// Plain draws the link as a line without an arrowhead.
func (link *LinkItem) Plain() *LinkItem { return link.drawn("---") }

// Both draws arrowheads at both ends of the link.
func (link *LinkItem) Both() *LinkItem { return link.drawn("<-->") }

func (link *LinkItem) drawn(line string) *LinkItem {
	link.line = line
	return link
}

func (link *LinkItem) writeMermaid(source *strings.Builder) {
	source.WriteString("  " + identifier(link.from) + " " + link.line + " ")
	if link.text != "" {
		source.WriteString("|" + quoted(link.text) + "| ")
	}
	source.WriteString(identifier(link.to) + "\n")
}
