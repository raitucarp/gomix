package diagram

import (
	"strings"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// Item is something a flowchart or a graph holds: a node or a link.
type Item interface {
	writeMermaid(source *strings.Builder)
	writeDot(source *strings.Builder, edge string)
}

// FlowchartComponent is a flowchart: nodes and the links between them.
type FlowchartComponent struct {
	direction Direction
	items     []Item
	label     string
}

// Flowchart draws nodes and the links between them, top to bottom unless
// Direction says otherwise. A link may name a node no Node describes; it
// is drawn as a box labelled with its id.
func Flowchart(items ...Item) *FlowchartComponent {
	return &FlowchartComponent{direction: DirectionTopToBottom, items: items}
}

// Direction sets the way the flowchart flows.
func (flowchart *FlowchartComponent) Direction(direction Direction) *FlowchartComponent {
	flowchart.direction = direction
	return flowchart
}

// Label describes the flowchart for screen readers.
func (flowchart *FlowchartComponent) Label(text string) *FlowchartComponent {
	flowchart.label = text
	return flowchart
}

// Source writes the flowchart as Mermaid source.
func (flowchart *FlowchartComponent) Source() string {
	var source strings.Builder
	source.WriteString("flowchart " + string(flowchart.direction) + "\n")
	for _, item := range flowchart.items {
		item.writeMermaid(&source)
	}
	return source.String()
}

// Element builds the flowchart's element.
func (flowchart *FlowchartComponent) Element() *element.HtmlElement {
	diagram := Diagram(flowchart.Source())
	if flowchart.label != "" {
		diagram.Label(flowchart.label)
	}
	return diagram.Element()
}

// Component returns the flowchart as a component, to style it.
func (flowchart *FlowchartComponent) Component() *components.Comp {
	return &components.Comp{El: flowchart.Element()}
}
