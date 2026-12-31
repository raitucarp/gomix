package markdown

// Flavour is a kind of Markdown: the syntax the source is read as.
type Flavour string

// The kinds of Markdown; GitHub's unless set.
const (
	// FlavourCommonMark is CommonMark alone, the standard every flavour
	// builds on.
	FlavourCommonMark Flavour = "commonmark"
	// FlavourGitHub is GitHub Flavored Markdown: CommonMark with tables,
	// strikethrough, task lists and links found in text, plus footnotes,
	// emoji shortcodes and an id on every heading, as GitHub shows it.
	FlavourGitHub Flavour = "github"
	// FlavourExtra is GitHub's flavour with the additions of PHP Markdown
	// Extra and SmartyPants: definition lists and smart punctuation.
	FlavourExtra Flavour = "extra"
)
