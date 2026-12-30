package ui

// layer wraps css in a cascade layer block.
func layer(name string, css string) string {
	return "@layer " + name + "{" + css + "}"
}
