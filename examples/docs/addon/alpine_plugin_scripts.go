package addon

// alpinePluginVersion is the release of the Alpine plugins the Alpine
// page loads.
const alpinePluginVersion = AlpineVersion

// alpinePluginScript is where a plugin's script is loaded from, as the
// plugin functions of the addon load it.
func alpinePluginScript(name string) string {
	return "https://cdn.jsdelivr.net/npm/@alpinejs/" + name + "@" + alpinePluginVersion + "/dist/cdn.min.js"
}

// alpinePluginScripts load the plugins the Alpine page's examples use, on
// that page alone. They run as the page is read, before the deferred
// Alpine core starts, so each plugin is registered in time.
func alpinePluginScripts() *HtmlElement {
	return Div(
		Script().Src(alpinePluginScript("collapse")),
		Script().Src(alpinePluginScript("intersect")),
		Script().Src(alpinePluginScript("mask")),
		Script().Src(alpinePluginScript("anchor")),
	).Element()
}
