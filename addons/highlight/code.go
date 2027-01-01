package highlight

import (
	"strconv"
	"strings"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// CodeComponent is a block of code the addon highlights: a <pre> holding a
// <code> that names its language.
type CodeComponent struct {
	pre  *element.HtmlElement
	code *element.HtmlElement
}

// Code makes a block of source code, in Go unless Language says otherwise.
// It reads left to right in every language, on a page written right to
// left as well.
func Code(source string) *CodeComponent {
	code := element.Code(element.Text(source)).Element()
	block := &CodeComponent{pre: element.Pre(code).Element().Dir(element.DirectionLtr), code: code}
	return block.Language(LanguageGo)
}

// Language names the language of the code.
func (block *CodeComponent) Language(language Language) *CodeComponent {
	block.code.AddAttribute(languageAttribute, string(language))
	return block
}

// LineNumbers numbers the lines.
func (block *CodeComponent) LineNumbers() *CodeComponent {
	block.pre.AddAttributeBool(lineNumbersAttribute)
	return block
}

// HighlightLines marks lines, counted from 1.
func (block *CodeComponent) HighlightLines(lines ...int) *CodeComponent {
	numbers := make([]string, len(lines))
	for index, line := range lines {
		numbers[index] = strconv.Itoa(line)
	}
	block.pre.AddAttribute(highlightLinesAttribute, strings.Join(numbers, ","))
	return block
}

// HighlightRange marks the lines from first to last, counted from 1.
func (block *CodeComponent) HighlightRange(first, last int) *CodeComponent {
	block.pre.AddAttribute(highlightLinesAttribute, strconv.Itoa(first)+"-"+strconv.Itoa(last))
	return block
}

// Transparent keeps the background of the element around the block.
func (block *CodeComponent) Transparent() *CodeComponent {
	block.pre.AddAttributeBool(transparentAttribute)
	return block
}

// Wrap breaks lines too long for the block onto the next line, so the block
// never scrolls sideways. The continuation of a wrapped line is indented,
// so it does not read as a line of its own.
func (block *CodeComponent) Wrap() *CodeComponent {
	block.pre.AddAttributeBool(wrapAttribute)
	return block
}

// Emphasize sets the first token of each word in bold, as the name a
// declaration declares, so the eye finds it in a long signature. A word
// matches a whole token, such as an identifier, never part of one.
func (block *CodeComponent) Emphasize(words ...string) *CodeComponent {
	block.pre.AddAttribute(emphasizeAttribute, strings.Join(words, " "))
	return block
}

// Element returns the <pre>.
func (block *CodeComponent) Element() *element.HtmlElement { return block.pre }

// Component returns the block as a component, to style it.
func (block *CodeComponent) Component() *components.Comp { return &components.Comp{El: block.pre} }
