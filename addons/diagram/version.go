package diagram

// Version is the Mermaid release the addon loads when it is given none:
// the latest release gomix was checked against.
const Version = "13.0.0"

// GraphvizVersion is the release of Viz.js, Graphviz compiled to
// WebAssembly, that draws DOT graphs.
const GraphvizVersion = "3.32.0"

// release is the version asked for, or Version when none was.
func release(versions []string) string {
	if len(versions) > 0 && versions[0] != "" {
		return versions[0]
	}
	return Version
}
