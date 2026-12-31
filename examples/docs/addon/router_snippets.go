package addon

import _ "embed"

// The router page's code, shown but not run there: app setup and layouts.
var (
	//go:embed snippets/router_install.txt
	routerInstallSnippet string
	//go:embed snippets/router_outlets.txt
	routerOutletsSnippet string
	//go:embed snippets/router_current.txt
	routerCurrentSnippet string
	//go:embed snippets/router_preload.txt
	routerPreloadSnippet string
	//go:embed snippets/router_transitions.txt
	routerTransitionsSnippet string
	//go:embed snippets/router_event.txt
	routerEventSnippet string
	//go:embed snippets/router_deferred.txt
	routerDeferredSnippet string
)
