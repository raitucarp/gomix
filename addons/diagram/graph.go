package diagram

import (
	"strings"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// GraphComponent is a graph of nodes and links that Graphviz lays out:
// the same Node and Link items a flowchart holds.
type GraphComponent struct {
	items      []Item
	direction  Direction
	engine     Engine
	undirected bool
	label      string
}

// Graph lays nodes and links out with Graphviz, its arrows pointing the
// way the links go, top to bottom unless Direction says otherwise. It is
// coloured with the theme's tokens, so it follows light and dark mode.
func Graph(items ...Item) *GraphComponent {
	return &GraphComponent{items: items, direction: DirectionTopToBottom, engine: EngineDot}
}

// Direction sets the way the graph's ranks run, for the dot engine.
func (graph *GraphComponent) Direction(direction Direction) *GraphComponent {
	graph.direction = direction
	return graph
}

// Engine chooses the Graphviz program that lays the graph out.
func (graph *GraphComponent) Engine(engine Engine) *GraphComponent {
	graph.engine = engine
	return graph
}

// Undirected draws links as lines without arrowheads, for a network
// rather than a flow.
func (graph *GraphComponent) Undirected() *GraphComponent {
	graph.undirected = true
	return graph
}

// Label describes the graph for screen readers.
func (graph *GraphComponent) Label(text string) *GraphComponent {
	graph.label = text
	return graph
}

// Source writes the graph in DOT.
func (graph *GraphComponent) Source() string {
	keyword, edge := "digraph", "->"
	if graph.undirected {
		keyword, edge = "graph", "--"
	}
	var source strings.Builder
	source.WriteString(keyword + " {\n")
	source.WriteString("  graph [rankdir=" + string(graph.direction) + ` bgcolor="transparent" pad=0.2 nodesep=0.4 ranksep=0.5]` + "\n")
	source.WriteString(`  node [shape=box style="rounded,filled" fontname="sans-serif" fontsize=12 margin="0.2,0.08"]` + "\n")
	source.WriteString(`  edge [fontname="sans-serif" fontsize=10 arrowsize=0.7]` + "\n")
	for _, item := range graph.items {
		item.writeDot(&source, edge)
	}
	source.WriteString("}\n")
	return source.String()
}

// Element builds the graph's element.
func (graph *GraphComponent) Element() *element.HtmlElement {
	dot := Dot(graph.Source()).Engine(graph.engine).Themed()
	if graph.label != "" {
		dot.Label(graph.label)
	}
	return dot.Element()
}

// Component returns the graph as a component, to style it.
func (graph *GraphComponent) Component() *components.Comp {
	return &components.Comp{El: graph.Element()}
}
