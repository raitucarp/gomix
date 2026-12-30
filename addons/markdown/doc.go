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
// trusted. RegisterComponents turns chosen tags into gomix components, so
// Markdown can hold components as JSX does: a tag becomes a component only
// if it was registered, and its attributes call the component's methods.
//
//	Markdown(notes).RegisterComponents(
//		MarkdownTag("Badge", Badge),
//		MarkdownTag("Alert", Alert),
//	)
//
// With those registered, <Badge variant="solid">new</Badge> is
// Badge(Text("new")).VariantSolid().
package markdown

//gomix:alias Markdown

//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
