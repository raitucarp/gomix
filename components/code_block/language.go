package code_block

// Language names the language of the code, as Chroma's lexers know it.
// Any lexer name or alias works, e.g. Language("rust"); an unknown one is
// shown as plain text.
type Language string

const (
	LanguageGo         Language = "go"
	LanguageJavaScript Language = "javascript"
	LanguageTypeScript Language = "typescript"
	LanguageHtml       Language = "html"
	LanguageCss        Language = "css"
	LanguageJson       Language = "json"
	LanguageYaml       Language = "yaml"
	LanguageShell      Language = "bash"
	LanguageSql        Language = "sql"
	LanguagePython     Language = "python"
	LanguageMarkdown   Language = "markdown"
	LanguageDiff       Language = "diff"
	LanguagePlainText  Language = "plaintext"
)
