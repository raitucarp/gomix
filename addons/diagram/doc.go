// Package diagram draws diagrams with Mermaid and graphs with Graphviz:
// flowcharts and graphs built from Go values, and any Mermaid diagram or
// DOT graph from its source.
//
// A Flowchart holds nodes and the links between them; nodes take shapes
// such as Round, Diamond or Database, and links can be dotted, thick or
// labelled. Diagram draws Mermaid source as it is, for sequence diagrams,
// timelines, Gantt charts and the rest: keep such source in a file and
// embed it.
//
//	Web(
//		DiagramAddon(),
//		PageAt("/", Page(
//			DiagramFlowchart(
//				DiagramNode("code", "Go code"),
//				DiagramNode("page", "HTML page").Round(),
//				DiagramNode("browser", "Browser").Stadium(),
//				DiagramLink("code", "page").Text("renders"),
//				DiagramLink("page", "browser").Dotted(),
//			).DirectionLeftToRight(),
//		)),
//	)
//
// Graph lays the same nodes and links out with Graphviz, with a choice of
// layout engines, and colours them with the theme's tokens; Dot draws DOT
// source as it is. Graphviz runs in the browser, compiled to WebAssembly
// by Viz.js.
//
// Only pages that hold a diagram load Mermaid or Graphviz, and only the
// one they use. Mermaid diagrams redraw in Mermaid's dark theme when the
// reader switches to dark mode, and graphs follow it through the
// stylesheet; without JavaScript the source shows as text.
package diagram

//gomix:alias Diagram

//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
