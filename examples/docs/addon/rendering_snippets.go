package addon

import _ "embed"

// Code shown on the math, chart, map, 3D and diagram pages but not run
// there, and the Mermaid source the diagram page draws.
var (
	//go:embed snippets/math_install.txt
	mathInstallSnippet string
	//go:embed snippets/chart_install.txt
	chartInstallSnippet string
	//go:embed snippets/map_install.txt
	mapInstallSnippet string
	//go:embed snippets/three_install.txt
	threeInstallSnippet string
	//go:embed snippets/diagram_install.txt
	diagramInstallSnippet string
	//go:embed snippets/diagram_embed.txt
	diagramEmbedSnippet string
	//go:embed snippets/sequence.mmd
	sequenceSource string
	//go:embed snippets/modules.dot
	modulesSource string
)
