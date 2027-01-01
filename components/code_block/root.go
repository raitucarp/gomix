package code_block

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/glyph"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"slices"
	"strconv"
)

// RootComponent is a block of highlighted source code.
type RootComponent struct {
	element     *element.HtmlElement
	source      string
	language    Language
	title       string
	lineNumbers bool
	copyButton  bool
	highlighted []int
}

// Root renders source as a code block, as plain text until Language names
// its language.
func Root(source string) *RootComponent {
	element := element.Div().Element()
	recipe.Part(element, ui.RootPart)
	block := &RootComponent{element: element, source: source}
	block.render()
	return block
}

// Language sets the language the code is highlighted as.
func (block *RootComponent) Language(language Language) *RootComponent {
	block.language = language
	block.element.AddAttribute("data-language", string(language))
	block.render()
	return block
}

// Title shows a title above the code, such as its file name.
func (block *RootComponent) Title(title string) *RootComponent {
	block.title = title
	block.render()
	return block
}

// LineNumbers numbers the lines. The numbers are not part of the text, so
// selecting or copying the code leaves them out.
func (block *RootComponent) LineNumbers() *RootComponent {
	block.lineNumbers = true
	block.render()
	return block
}

// HighlightLines draws the lines with the given numbers, counted from 1,
// in the palette's colours.
func (block *RootComponent) HighlightLines(lines ...int) *RootComponent {
	block.highlighted = append(block.highlighted, lines...)
	block.render()
	return block
}

// CopyButton adds a button that copies the code to the clipboard. It is
// in the header when the block has a title, and floats over the code's
// corner otherwise.
func (block *RootComponent) CopyButton() *RootComponent {
	block.copyButton = true
	block.render()
	return block
}

// WrapLines wraps long lines instead of scrolling them sideways.
func (block *RootComponent) WrapLines() *RootComponent {
	recipe.Set(block.element, keyWrap, "true")
	return block
}

// Variant sets the code block's look.
func (block *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(block.element, ui.KeyVariant, string(variant))
	return block
}

// Size sets the size of the code block's text.
func (block *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(block.element, ui.KeySize, string(size))
	return block
}

// Palette sets the colours of the highlighted lines and the focus ring.
func (block *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(block.element, palette)
	return block
}

// Element returns the code block's element.
func (block *RootComponent) Element() *element.HtmlElement { return block.element }

// Component returns the code block for utility styles.
func (block *RootComponent) Component() *components.Comp { return &components.Comp{El: block.element} }

// render rebuilds the block's parts from its options.
func (block *RootComponent) render() {
	node := block.element.GetNode()
	for node.FirstChild != nil {
		node.RemoveChild(node.FirstChild)
	}

	switch {
	case block.title != "":
		title := element.Span(element.Text(block.title)).Element()
		recipe.Part(title, partTitle)
		header := element.Div(title).Element()
		recipe.Part(header, partHeader)
		if block.copyButton {
			header.Children(copyTrigger())
		}
		block.element.Children(header)
	case block.copyButton:
		trigger := copyTrigger()
		trigger.AddAttributeBool("data-floating")
		block.element.Children(trigger)
	}

	block.element.Children(block.content())
	if block.copyButton {
		status := element.Span().Element()
		status.Role("status")
		recipe.Part(status, partCopyStatus)
		block.element.Children(status)
	}
}

// content renders the code: a pre element holding one line element per
// line, each holding its number and its highlighted tokens.
func (block *RootComponent) content() *element.HtmlElement {
	code := element.Span().Element()
	code.ChangeTagName("code")
	recipe.Part(code, partCode)

	for index, segments := range tokenize(block.source, block.language) {
		number := index + 1
		line := element.Span().Element().Class(recipe.ClassOf(partLine))
		line.AddAttribute("data-line", strconv.Itoa(number))
		if slices.Contains(block.highlighted, number) {
			line.AddAttributeBool("data-highlighted")
		}
		if block.lineNumbers {
			label := element.Span(element.Text(strconv.Itoa(number))).Element().Class(recipe.ClassOf(partLineNumber))
			label.Aria("hidden", "true")
			line.Children(label)
		}
		for _, piece := range segments {
			if piece.kind == kindPlain {
				line.Children(element.Text(piece.text))
			} else {
				line.Children(element.Span(element.Text(piece.text)).Element().Class(recipe.ClassOf(string(piece.kind))))
			}
		}
		code.Children(line)
	}

	// Code reads left to right in every language, on a page written right
	// to left as well.
	content := element.Pre(code).Element().Dir(element.DirectionLtr)
	recipe.Part(content, partContent)
	content.TabIndex(0) // the code may scroll sideways
	return content
}

// copyTrigger renders the button that copies the code.
func copyTrigger() *element.HtmlElement {
	copyIcon := glyph.Render(ui.GlyphCopy)
	recipe.Part(copyIcon, partCopyIcon)
	copiedIcon := glyph.Render(ui.GlyphCheck)
	recipe.Part(copiedIcon, partCopiedIcon)

	trigger := element.Button(copyIcon, copiedIcon).Element()
	trigger.AddAttribute("type", "button")
	trigger.AriaTranslation("label", messages.Messages.CopyCode())
	trigger.TitleTranslation(messages.Messages.CopyCode())
	trigger.AttributeTranslation("data-copied-label", messages.Messages.Copied())
	recipe.Part(trigger, partCopyTrigger)
	return trigger
}
