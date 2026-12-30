package diagram

import "encoding/json"

// settings tell the page's diagram script where to load Mermaid and
// Graphviz from.
type settings struct {
	Mermaid  string `json:"mermaid"`
	Graphviz string `json:"graphviz"`
}

// settingsFor writes the settings of a Mermaid and a Viz.js release as
// JSON.
func settingsFor(mermaidRelease, graphvizRelease string) string {
	data, err := json.Marshal(settings{
		Mermaid:  cdnUrl + mermaidRelease + "/dist/mermaid.esm.min.mjs",
		Graphviz: graphvizUrl + graphvizRelease + "/dist/viz.js",
	})
	if err != nil {
		panic("gomix diagram: " + err.Error())
	}
	return string(data)
}
