// Package highlight colours source code on the server, with Chroma.
//
// Install the addon and every code block on a page is highlighted when the
// page renders: a <pre> holding a <code> whose class names its language, as
// in class="language-go", or whose data-language attribute does. The page
// gets no highlighting script, only the CSS of the colours its code uses,
// for light mode and dark mode. Dark mode follows the reader's system
// setting, or the colour scheme the page picks with
// theme.ColorSchemeAttribute.
//
//	Web(
//		HighlightAddon(HighlightLight(HighlightStyleGitHub), HighlightDark(HighlightStyleGitHubDark)),
//		PageAt("/", Page(HighlightCode(source).LanguageGo().LineNumbers().HighlightLines(3, 4))),
//	)
//
// Code builds a block in Go; a block written as HTML, such as one rendered
// from Markdown, is highlighted the same way. A block can number its lines
// (data-line-numbers) and mark some of them (data-highlight-lines="3,5-7").
package highlight

//gomix:alias Highlight

//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
