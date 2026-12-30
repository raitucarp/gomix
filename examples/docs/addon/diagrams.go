package addon

func init() {
	Register(DocumentationPage{
		Section: Addons,
		Order:   9,
		Slug:    "diagrams",
		Title:   "Diagrams",
		Summary: "Flowcharts and graphs from Go values with Mermaid and Graphviz, and any Mermaid or DOT source.",
		Icon:    AddonIcon("diagrams"),
		Content: diagramsPage,
	})
}

func diagramsPage() IsComponent {
	return Content(
		Headline("Diagrams"),
		Lead("The diagram addon draws diagrams with Mermaid and graphs with Graphviz: flowcharts and graphs you build from Go values, and any Mermaid diagram or DOT graph from its source."),
		Subheading("Install"),
		CodeListing(diagramInstallSnippet),
		Paragraph("Only pages that hold a diagram load Mermaid or Graphviz, only the one they use, and only when the first diagram needs it. Graphviz runs in the browser, compiled to WebAssembly by Viz.js. Without JavaScript the source shows as text."),

		Subheading("Flowcharts"),
		Paragraph("DiagramFlowchart holds nodes and the links between them. DiagramNode takes an id, which links name, and a label; DiagramLink joins two ids. Labels are quoted for you, so any text is safe."),
		Example("How a gomix page is made", diagramPipeline),

		Subheading("Shapes and links"),
		Paragraph("A node is a box unless it is Round, Stadium, Circle, Diamond, Hexagon, Database, Subroutine or Slanted. A link is an arrow unless it is Dotted, Thick, Plain or Both, and Text writes on it. DirectionTopToBottom, DirectionLeftToRight and the others choose the flow."),
		Example("A decision", diagramDecision),

		Subheading("Any Mermaid diagram"),
		Paragraph("Diagram draws Mermaid source as it is: sequence diagrams, class diagrams, state diagrams, timelines, Gantt charts and the rest. Keep the source in a file and embed it, rather than writing it in a Go string."),
		CodeListing(diagramEmbedSnippet),
		Example("A sequence diagram from an embedded file", diagramSequence),

		Subheading("Graphs with Graphviz"),
		Paragraph("DiagramGraph lays the same nodes and links out with Graphviz instead of Mermaid. It takes the theme's colours through the stylesheet, so it follows light and dark mode without being drawn again."),
		Example("A service graph", diagramServices),
		Paragraph("A layout engine suits each kind of graph: EngineDot ranks a flow, EngineNeato and EngineForceDirected spread a network like springs, EngineCircular sets it in a circle, EngineRadial in rings round the first node. Undirected drops the arrowheads."),
		Example("A network, laid out in a circle", diagramNetwork),

		Subheading("DOT source"),
		Paragraph("DiagramDot draws a graph written in DOT as it is, with clusters, ranks and every attribute Graphviz knows. Embed the .dot file as you would Mermaid source. Themed gives it the theme's colours in place of its own."),
		Example("Clusters from an embedded .dot file", diagramModules),

		Subheading("Every function"),
		DataTable(
			[]string{"Function", "What it does"},
			[]string{"DiagramAddon(version ...string)", "Draws diagrams with Mermaid: DiagramVersion, or the release given."},
			[]string{"DiagramFlowchart(items...)", "A flowchart; Direction and Label set it up, Source returns its Mermaid source."},
			[]string{"DiagramNode(id, label)", "A node; Round, Stadium, Circle, Diamond, Hexagon, Database, Subroutine and Slanted shape it."},
			[]string{"DiagramLink(from, to)", "A link; Text labels it, Dotted, Thick, Plain and Both draw it."},
			[]string{"Diagram(source)", "Any Mermaid diagram, from its source; Label names it for screen readers."},
			[]string{"DiagramGraph(items...)", "The same nodes and links laid out by Graphviz; Direction, Engine, Undirected and Label set it up, Source returns its DOT."},
			[]string{"DiagramDot(source)", "Any DOT graph, from its source; Engine, Themed and Label set it up."},
			[]string{"DiagramGraphvizVersion", "The Viz.js release that draws DOT graphs."},
		),
		ExternalLink("Mermaid syntax", "https://mermaid.js.org/intro/syntax-reference.html"),
	)
}
