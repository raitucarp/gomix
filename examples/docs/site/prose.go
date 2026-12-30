package site

// Headline is a page's title.
func Headline(text string) *HtmlElement {
	return H1(Text(text)).Element().Style(headlineStyle...)
}

// Lead is the sentence under a page's title that says what the page is
// about.
func Lead(text string) *HtmlElement {
	return P(Text(text)).Element().Style(leadStyle...)
}

// Subheading starts a part of a page.
func Subheading(text string) *HtmlElement {
	return H2(Text(text)).Element().Style(subheadingStyle...)
}

// Minor starts a smaller part of a page.
func Minor(text string) *HtmlElement {
	return H3(Text(text)).Element().Style(minorStyle...)
}

// Paragraph is a paragraph of text.
func Paragraph(text string) *HtmlElement {
	return P(Text(text)).Element().Style(paragraphStyle...)
}

// Bullets is a bulleted list.
func Bullets(items ...string) *HtmlElement {
	list := Ul().Element().Style(bulletsStyle...)
	for _, item := range items {
		list.Children(Li(Text(item)))
	}
	return list
}

// Note is a short aside, such as a component's status.
func Note(text string) *HtmlElement {
	return P(Text(text)).Element().Style(noteStyle...)
}

// ExternalLink links to another site.
func ExternalLink(text string, address string) *HtmlElement {
	return P(A(Text(text)).Href(address).Element().Style(linkStyle...)).Element()
}

// CodeListing shows source code as a block of its own: a listing, a command
// or a file, or the code of an Example. Code is the code component, which
// takes the look of the pre element around it.
func CodeListing(source string) *HtmlElement {
	return Pre(Code(Text(source)).Element().Style(codeStyle...)).Element().Style(codeBlockStyle...)
}

// InlineCode is code within a sentence, in the code component.
func InlineCode(source string) *HtmlElement {
	return Code(Text(source)).Element().Style(inlineCodeStyle...)
}

// Content holds a page's blocks.
func Content(blocks ...IsElement) IsComponent {
	return Div(blocks...)
}
