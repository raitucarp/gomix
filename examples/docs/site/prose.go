package site

// Headline is a page's title.
func Headline[Said Words](text Said) *HtmlElement {
	return written(H1(said(text)).Element().Style(headlineStyle...), text)
}

// Lead is the sentence under a page's title that says what the page is
// about.
func Lead[Said Words](text Said) *HtmlElement {
	return written(P(said(text)).Element().Style(leadStyle...), text)
}

// Subheading starts a part of a page.
func Subheading[Said Words](text Said) *HtmlElement {
	return written(H2(said(text)).Element().Style(subheadingStyle...), text)
}

// Minor starts a smaller part of a page.
func Minor(text string) *HtmlElement {
	return written(H3(Text(text)).Element().Style(minorStyle...), text)
}

// Paragraph is a paragraph of text.
func Paragraph[Said Words](text Said) *HtmlElement {
	return written(P(said(text)).Element().Style(paragraphStyle...), text)
}

// Bullets is a bulleted list.
func Bullets(items ...string) *HtmlElement {
	list := Ul().Element().Style(bulletsStyle...).InLanguage(LanguageEnglish)
	for _, item := range items {
		list.Children(Li(Text(item)))
	}
	return list
}

// Note is a short aside, such as a component's status.
func Note(text string) *HtmlElement {
	return written(P(Text(text)).Element().Style(noteStyle...), text)
}

// ExternalLink links to another site.
func ExternalLink(text string, address string) *HtmlElement {
	return P(A(Text(text)).Href(address).Element().Style(linkStyle...)).Element()
}

// InlineCode is code within a sentence, in the code component.
func InlineCode(source string) *HtmlElement {
	return Code(Text(source)).Element().Style(inlineCodeStyle...)
}

// Content holds a page's blocks.
func Content(blocks ...IsElement) IsComponent {
	return Div(blocks...)
}
