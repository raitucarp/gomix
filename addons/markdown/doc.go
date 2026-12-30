// Package markdown renders Markdown as gomix elements: CommonMark, GitHub
// Flavored Markdown and the common extensions, such as footnotes,
// definition lists, emoji and smart punctuation.
//
// Markdown takes the source and gives a component, set in the prose style
// of the theme:
//
//	Page(
//		Markdown(readme),
//	)
//
// Keep long Markdown in a file and embed it, rather than writing it in a Go
// string.
//
// Raw HTML in the source is left out unless AllowHTML says the source is
// trusted.
package markdown

//gomix:alias Markdown

//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
