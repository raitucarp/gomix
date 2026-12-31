package addon

func diagramPipeline() IsComponent {
	return DiagramFlowchart(
		DiagramNode("code", "Go code").Stadium(),
		DiagramNode("tree", "Component tree").Round(),
		DiagramNode("css", "Scoped CSS"),
		DiagramNode("page", "HTML page"),
		DiagramNode("server", "Served on request").Hexagon(),
		DiagramNode("static", "Static site").Database(),
		DiagramLink("code", "tree").Text("builds"),
		DiagramLink("tree", "css").Text("styles"),
		DiagramLink("tree", "page").Thick(),
		DiagramLink("css", "page"),
		DiagramLink("page", "server"),
		DiagramLink("page", "static").Dotted().Text("-ssg"),
	).DirectionLeftToRight().Label("Go code builds a component tree, which becomes a page served or written to disk")
}

func diagramDecision() IsComponent {
	return DiagramFlowchart(
		DiagramNode("request", "Request arrives").Stadium(),
		DiagramNode("htmx", "From htmx?").Diamond(),
		DiagramNode("fragment", "Send a fragment").Round(),
		DiagramNode("page", "Send the whole page").Round(),
		DiagramNode("done", "Browser swaps or shows it").Stadium(),
		DiagramLink("request", "htmx"),
		DiagramLink("htmx", "fragment").Text("yes"),
		DiagramLink("htmx", "page").Text("no"),
		DiagramLink("fragment", "done"),
		DiagramLink("page", "done"),
	)
}

func diagramSequence() IsComponent {
	return Diagram(sequenceSource).Label("A browser asks the server for orders, then for a second page with htmx")
}

func diagramServices() IsComponent {
	return DiagramGraph(
		DiagramNode("browser", "Browser").Stadium(),
		DiagramNode("gomix", "gomix app"),
		DiagramNode("graphql", "GraphQL API").Hexagon(),
		DiagramNode("sqlite", "SQLite").Database(),
		DiagramNode("cache", "Cache").Database(),
		DiagramNode("mail", "Mail queue").Subroutine(),
		DiagramLink("browser", "gomix").Text("pages, fragments").Thick(),
		DiagramLink("gomix", "graphql").Text("queries"),
		DiagramLink("graphql", "sqlite"),
		DiagramLink("graphql", "cache").Dotted(),
		DiagramLink("gomix", "mail").Dotted().Text("sign-ups"),
	).DirectionLeftToRight().Label("The browser talks to a gomix app, which queries a GraphQL API backed by SQLite")
}

func diagramNetwork() IsComponent {
	return DiagramGraph(
		DiagramNode("go", "Go").Circle(),
		DiagramNode("gomix", "gomix").Circle(),
		DiagramNode("htmx", "htmx").Circle(),
		DiagramNode("alpine", "Alpine").Circle(),
		DiagramNode("katex", "KaTeX").Circle(),
		DiagramNode("three", "three.js").Circle(),
		DiagramNode("chart", "Chart.js").Circle(),
		DiagramNode("mermaid", "Mermaid").Circle(),
		DiagramLink("go", "gomix"),
		DiagramLink("gomix", "htmx"),
		DiagramLink("gomix", "alpine"),
		DiagramLink("gomix", "katex"),
		DiagramLink("gomix", "three"),
		DiagramLink("gomix", "chart"),
		DiagramLink("gomix", "mermaid"),
		DiagramLink("htmx", "alpine"),
	).Undirected().EngineCircular()
}

func diagramModules() IsComponent {
	return DiagramDot(modulesSource).Themed().Label("The core module's packages and the addons that build on gomix")
}
