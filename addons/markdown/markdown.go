package markdown

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// MarkdownComponent is Markdown rendered as elements. The source is read
// when the component is first rendered, so its options can come in any
// order.
type MarkdownComponent struct {
	source   string
	settings settings
	rendered *element.HtmlElement
}

// Markdown renders Markdown source, as GitHub reads it unless Flavour says
// otherwise, in the prose style of the theme.
func Markdown(source string) *MarkdownComponent {
	return &MarkdownComponent{source: source, settings: settings{flavour: FlavourGitHub, tags: map[string]TagDefinition{}}}
}

// Flavour chooses the kind of Markdown the source is written in.
func (markdown *MarkdownComponent) Flavour(flavour Flavour) *MarkdownComponent {
	markdown.settings.flavour = flavour
	return markdown
}

// Footnotes reads [^1] as a reference to a footnote, which "[^1]: text"
// writes at the end.
func (markdown *MarkdownComponent) Footnotes() *MarkdownComponent {
	markdown.settings.footnotes = true
	return markdown
}

// DefinitionLists reads a term followed by lines starting with ": " as a
// definition list.
func (markdown *MarkdownComponent) DefinitionLists() *MarkdownComponent {
	markdown.settings.definitionLists = true
	return markdown
}

// Typographer writes smart punctuation: curly quotes, dashes from -- and
// ---, and an ellipsis from ...
func (markdown *MarkdownComponent) Typographer() *MarkdownComponent {
	markdown.settings.typographer = true
	return markdown
}

// Emoji reads shortcodes such as :tada: as the emoji they name.
func (markdown *MarkdownComponent) Emoji() *MarkdownComponent {
	markdown.settings.emoji = true
	return markdown
}

// HeadingIds gives every heading an id made from its text, so a link can
// point at it.
func (markdown *MarkdownComponent) HeadingIds() *MarkdownComponent {
	markdown.settings.headingIds = true
	return markdown
}

// HardWraps keeps each line break of a paragraph, as a chat message does,
// instead of joining the lines.
func (markdown *MarkdownComponent) HardWraps() *MarkdownComponent {
	markdown.settings.hardWraps = true
	return markdown
}

// AllowHTML keeps raw HTML in the source as it is. Use it only for source
// you trust: without it, raw HTML is left out, except tags registered with
// RegisterComponents.
func (markdown *MarkdownComponent) AllowHTML() *MarkdownComponent {
	markdown.settings.allowHTML = true
	return markdown
}

// Bare leaves out the prose style, for Markdown set inside a component that
// styles its content itself.
func (markdown *MarkdownComponent) Bare() *MarkdownComponent {
	markdown.settings.bare = true
	return markdown
}

// CodeBlocks renders each fenced code block with render, which is given the
// block's language, as written after the opening fence, and its source.
// Use it to highlight code with the highlight addon.
func (markdown *MarkdownComponent) CodeBlocks(render func(language string, source string) element.IsElement) *MarkdownComponent {
	markdown.settings.codeBlocks = render
	return markdown
}

// Element renders the Markdown and returns the element that holds it.
func (markdown *MarkdownComponent) Element() *element.HtmlElement {
	if markdown.rendered == nil {
		markdown.rendered = render(markdown.source, markdown.settings)
	}
	return markdown.rendered
}

// Component returns the Markdown as a component, to style it.
func (markdown *MarkdownComponent) Component() *components.Comp {
	return &components.Comp{El: markdown.Element()}
}
