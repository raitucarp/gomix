package addon

import _ "embed"

// The Markdown the markdown page renders, and its install snippet.
var (
	//go:embed snippets/markdown_get.txt
	markdownGetSnippet string
	//go:embed snippets/markdown_install.txt
	markdownInstallSnippet string
	//go:embed snippets/harbour_guide.md
	harbourGuide string
	//go:embed snippets/harbour_glossary.md
	harbourGlossary string
	//go:embed snippets/harbour_script.md
	harbourScript string
	//go:embed snippets/ferry_notice.md
	ferryNotice string
	//go:embed snippets/quoted_notice.md
	quotedNotice string
	//go:embed snippets/raw_notice.md
	rawNotice string
	//go:embed snippets/trusted_notice.md
	trustedNotice string
)
