package site

import (
	"path"
	"strings"
)

// CodeListing shows source code in a window like a text editor's: a title
// bar with the file's name and a button that copies the code, over the
// code, highlighted. Long lines wrap, so a listing never scrolls sideways.
// The language is guessed from the code; Go unless it looks like a
// command, HTML, CSS or JavaScript.
func CodeListing(source string) *HtmlElement {
	language := guessLanguage(source)
	return codeWindow(fileNames[language], source, language)
}

// CodeFile shows a file's source in a code window titled with its name.
func CodeFile(name string, source string) *HtmlElement {
	if language, known := fileLanguages[path.Ext(name)]; known {
		return codeWindow(name, source, language)
	}
	return codeWindow(name, source, guessLanguage(source))
}

// fileLanguages are the languages of files, by extension.
var fileLanguages = map[string]HighlightLanguage{
	".go":   HighlightLanguageGo,
	".md":   HighlightLanguageMarkdown,
	".html": HighlightLanguageHtml,
	".css":  HighlightLanguageCss,
	".js":   HighlightLanguageJavaScript,
	".json": HighlightLanguageJson,
}

// codeListing shows source in a language, in a window named for it.
func codeListing(source string, language HighlightLanguage) *HtmlElement {
	return codeWindow(fileNames[language], source, language)
}

// codeWindow shows source in a window titled name.
func codeWindow(name string, source string, language HighlightLanguage) *HtmlElement {
	if name == "" {
		name = "code"
	}
	block := HighlightCode(source).Language(language).Wrap()
	block.Element().Style(codeBlockStyle...)
	return Div(
		Div(
			Span().Element().Style(append(windowDotStyle, BgColor(Literal("#ff5f57")))...),
			Span().Element().Style(append(windowDotStyle, BgColor(Literal("#febc2e")))...),
			Span().Element().Style(append(windowDotStyle, BgColor(Literal("#28c840")))...),
			Span(Text(name)).Element().Style(windowNameStyle...),
			Clipboard(source, ClipboardTrigger()).SizeXs(),
		).Element().Style(windowBarStyle...),
		block,
	).Element().Dir(DirectionLtr).Style(codeListingStyle...)
}

// fileNames title the windows of listings whose file is not named.
var fileNames = map[HighlightLanguage]string{
	HighlightLanguageGo:         "example.go",
	HighlightLanguageHtml:       "index.html",
	HighlightLanguageCss:        "styles.css",
	HighlightLanguageJavaScript: "script.js",
	HighlightLanguageJson:       "data.json",
	HighlightLanguageShell:      "Terminal",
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
	codeListingStyle = []ApplyProp{
		Mb(5), Border(), BorderColor(TokenEdgeFaint), RoundedXl(), OverflowHidden(), BgColor(TokenSurfaceCard),
	}
	windowBarStyle = []ApplyProp{
		CssFlex(), ItemsCenter(), Gap(2), Px(3), Py(1.5), BorderB(), BorderColor(TokenEdgeFaint),
	}
	windowDotStyle  = []ApplyProp{W(3), H(3), RoundedFull(), FlexNone()}
	windowNameStyle = []ApplyProp{Grow(), Ml(2), FontMono(), TextXs(), TextColor(TokenInkSoft), Truncate()}
	codeBlockStyle  = []ApplyProp{FontMono(), TextSm(), Leading(6), Px(4), Py(4), M(0)}
)
