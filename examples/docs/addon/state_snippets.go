package addon

import _ "embed"

// The state page's code, shown but not run there.
var (
	//go:embed snippets/state_install.txt
	stateInstallSnippet string
	//go:embed snippets/state_values.txt
	stateValuesSnippet string
	//go:embed snippets/state_compiled.txt
	stateCompiledSnippet string
	//go:embed snippets/state_events.txt
	stateEventsSnippet string
	//go:embed snippets/state_machine.txt
	stateMachineSnippet string
	//go:embed snippets/state_machine_nested.txt
	stateMachineNestedSnippet string
)
