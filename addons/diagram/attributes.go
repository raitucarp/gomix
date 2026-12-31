package diagram

// The attributes of the elements the addon writes.
const (
	// diagramAttribute marks an element whose text is a diagram's source;
	// its value names the language, mermaidLanguage or dotLanguage.
	diagramAttribute = "data-diagram"
	// engineAttribute names the Graphviz layout engine of a DOT graph.
	engineAttribute = "data-diagram-engine"
	// themedAttribute marks a DOT graph the stylesheet colours with the
	// theme's tokens, so it follows light and dark mode.
	themedAttribute = "data-diagram-themed"
	// settingsAttribute marks the JSON that tells the page's script where
	// to load Mermaid and Graphviz from.
	settingsAttribute = "data-diagram-settings"
)

// The languages a diagram's source can be written in.
const (
	mermaidLanguage = "mermaid"
	dotLanguage     = "dot"
)
