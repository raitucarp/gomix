package highlight

// Language names the language of a block, as Chroma's lexers know it. Any
// lexer name or alias works, as in Language("rust"); a block in a language
// no lexer knows is left as plain text.
type Language string

const (
	LanguageGo         Language = "go"
	LanguageHtml       Language = "html"
	LanguageCss        Language = "css"
	LanguageJavaScript Language = "javascript"
	LanguageTypeScript Language = "typescript"
	LanguageJson       Language = "json"
	LanguageYaml       Language = "yaml"
	LanguageToml       Language = "toml"
	LanguageSql        Language = "sql"
	LanguageGraphQL    Language = "graphql"
	LanguageShell      Language = "bash"
	LanguagePowerShell Language = "powershell"
	LanguageDockerfile Language = "docker"
	LanguageMarkdown   Language = "markdown"
	LanguageDiff       Language = "diff"
	LanguagePlainText  Language = "plaintext"
)
