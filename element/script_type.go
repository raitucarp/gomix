package element

// ScriptType is what a script element holds, set with TypeOf.
type ScriptType string

const (
	// ScriptTypeModule is JavaScript loaded as a module.
	ScriptTypeModule ScriptType = "module"
	// ScriptTypeStructuredData is JSON-LD: data about the page, in the
	// schema.org vocabulary, that search engines read.
	ScriptTypeStructuredData ScriptType = "application/ld+json"
)

// TypeOf sets what the script holds.
func (s *script) TypeOf(scriptType ScriptType) *script {
	s.el.AddAttribute("type", string(scriptType))
	return s
}
