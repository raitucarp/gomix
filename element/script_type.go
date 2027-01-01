package element

// ScriptType is what a script element holds, set with Type. Without one a
// script is classic JavaScript.
type ScriptType string

const (
	// ScriptTypeModule is JavaScript loaded as a module.
	ScriptTypeModule ScriptType = "module"
	// ScriptTypeImportMap maps the names modules import to addresses.
	ScriptTypeImportMap ScriptType = "importmap"
	// ScriptTypeSpeculationRules lists pages the browser may fetch or
	// render before the reader follows a link to them.
	ScriptTypeSpeculationRules ScriptType = "speculationrules"
	// ScriptTypeJSON is data for the page's scripts to read, which the
	// browser does not run.
	ScriptTypeJSON ScriptType = "application/json"
	// ScriptTypeStructuredData is JSON-LD: data about the page, in the
	// schema.org vocabulary, that search engines read.
	ScriptTypeStructuredData ScriptType = "application/ld+json"
	// ScriptTypeInert is a script the browser keeps but does not run,
	// until a script of the page gives it another type.
	ScriptTypeInert ScriptType = "text/plain"
)

// Type sets what the script holds.
func (s *script) Type(scriptType ScriptType) *script {
	s.el.AddAttribute("type", string(scriptType))
	return s
}
