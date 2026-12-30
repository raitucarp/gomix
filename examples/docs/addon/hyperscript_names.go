package addon

// The script address and ids of the hyperscript page's examples.
const (
	// hyperscriptVersion is the hyperscript release the hyperscript page
	// loads: the one HyperScriptAddon loads by default.
	hyperscriptVersion = HyperScriptVersion
	// hyperscriptScript is where the hyperscript page loads hyperscript
	// from; WebAddons(HyperScriptAddon) would load it on every page.
	hyperscriptScript = "https://cdn.jsdelivr.net/npm/hyperscript.org@" + hyperscriptVersion + "/dist/_hyperscript.min.js"

	hyperscriptCardId  = "addon-hyperscript-card"
	hyperscriptTypedId = "addon-hyperscript-typed"
)
