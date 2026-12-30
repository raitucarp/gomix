package addon

import _ "embed"

// Code shown on the addon pages but not run there: app setup, commands and
// server code.
var (
	//go:embed snippets/install.txt
	installSnippet string
	//go:embed snippets/get_modules.txt
	getModulesSnippet string
	//go:embed snippets/alias_include.txt
	aliasIncludeSnippet string
	//go:embed snippets/page_script.txt
	pageScriptSnippet string
	//go:embed snippets/alpine_install.txt
	alpineInstallSnippet string
	//go:embed snippets/alpine_layout.txt
	alpineLayoutSnippet string
	//go:embed snippets/alpine_embed.txt
	alpineEmbedSnippet string
	//go:embed snippets/alpine_plugins.txt
	alpinePluginsSnippet string
	//go:embed snippets/htmx_install.txt
	htmxInstallSnippet string
	//go:embed snippets/htmx_fragment.txt
	htmxFragmentSnippet string
	//go:embed snippets/hyperscript_install.txt
	hyperscriptInstallSnippet string
	//go:embed snippets/hyperscript_definitions.txt
	hyperscriptDefinitionsSnippet string
	//go:embed snippets/hyperscript_compiled.txt
	hyperscriptCompiledSnippet string
	//go:embed snippets/normalize_install.txt
	normalizeInstallSnippet string
	//go:embed snippets/normalize_layers.txt
	normalizeLayersSnippet string
	//go:embed snippets/normalize_own.txt
	normalizeOwnSnippet string
	//go:embed snippets/fonts_install.txt
	fontsInstallSnippet string
)
