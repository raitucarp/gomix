// Package code_block renders a block of source code, highlighted on the
// server.
//
// The code is split into tokens by Chroma's lexer for its language and
// each token is coloured with the theme's semantic tokens, so the colours
// follow light and dark mode and the page needs no highlighting script. A
// block can have a title, line numbers, highlighted lines and a copy
// button; only the copy button uses a small script.
//
//	CodeBlock(source).LanguageGo().Title("main.go").LineNumbers().
//		HighlightLines(3, 4).CopyButton()
package code_block

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph,components/internal/messages -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
