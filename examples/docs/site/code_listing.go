package site

import "strings"

// CodeListing shows source code as a block of its own, highlighted, with
// a button that copies it: a listing, a command or a file, or the code of
// an Example. The language is guessed from the code; Go unless it looks
// like a command, HTML, CSS or JavaScript.
func CodeListing(source string) *HtmlElement {
	return codeListing(source, guessLanguage(source))
}

// codeListing shows source in a language.
func codeListing(source string, language HighlightLanguage) *HtmlElement {
	block := HighlightCode(source).Language(language)
	block.Element().Style(codeBlockStyle...)
	return Div(
		block,
		Clipboard(source, ClipboardTrigger()).SizeSm().Element().Style(copyButtonStyle...),
	).Element().Style(codeListingStyle...)
}

// guessLanguage tells a shell command, markup or a stylesheet from Go.
func guessLanguage(source string) HighlightLanguage {
	first := strings.TrimSpace(source)
	for _, prefix := range []string{"go ", "git ", "$ ", "./", "curl ", "npm ", "cd ", "mkdir ", "export ", "docker "} {
		if strings.HasPrefix(first, prefix) {
			return HighlightLanguageShell
		}
	}
	switch {
	case strings.HasPrefix(first, "<"):
		return HighlightLanguageHtml
	case strings.HasPrefix(first, "{") || strings.HasPrefix(first, "["):
		return HighlightLanguageJson
	case strings.HasPrefix(first, "@layer") || strings.HasPrefix(first, ":root") || strings.HasPrefix(first, "."):
		return HighlightLanguageCss
	case strings.HasPrefix(first, "document.") || strings.HasPrefix(first, "(() =>") || strings.HasPrefix(first, "function "):
		return HighlightLanguageJavaScript
	}
	return HighlightLanguageGo
}

var (
	codeListingStyle = []ApplyProp{Relative(), Mb(5)}
	codeBlockStyle   = []ApplyProp{
		FontMono(), TextSm(), Leading(6), Px(4), Py(4), RoundedXl(), Border(), BorderColor(TokenEdgeFaint), OverflowXAuto(), M(0),
	}
	copyButtonStyle = []ApplyProp{Absolute(), Top(2), Right(2)}
)
