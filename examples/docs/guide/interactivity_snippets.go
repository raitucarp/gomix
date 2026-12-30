package guide

import _ "embed"

// Code the interactivity guide shows but does not run.
var (
	//go:embed snippets/interactivity_install.txt
	interactivityInstallSnippet string
	//go:embed snippets/interactivity_tree.txt
	interactivityTreeSnippet string
)
