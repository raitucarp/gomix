package reference

// comment renders a doc comment: its paragraphs, headings, code and lists.
// A heading in a comment is a small one, so it stays out of the page's
// table of contents, and code is a plain block rather than an editor
// window, which would outweigh the comment around it.
func comment(blocks []CommentBlock) []IsElement {
	var rendered []IsElement
	for _, block := range blocks {
		switch block.Kind {
		case BlockParagraph:
			rendered = append(rendered, P(Text(block.Text)).Element().Style(commentParagraphStyle...))
		case BlockHeading:
			rendered = append(rendered, H4(Text(block.Text)).Element().Style(commentHeadingStyle...))
		case BlockCode:
			rendered = append(rendered, codeBlock(block.Text))
		case BlockList:
			list := Ul().Element().Style(commentListStyle...)
			for _, item := range block.Items {
				list.Children(Li(Text(item)))
			}
			rendered = append(rendered, list)
		}
	}
	return rendered
}

// codeBlock shows code as it is written, wrapping long lines rather than
// scrolling sideways.
func codeBlock(source string) *HtmlElement {
	return Pre(HtmlCode(Text(source))).Element().Style(codeBlockStyle...)
}

var (
	commentParagraphStyle = []ApplyProp{M(0), Mt(2), TextColor(TokenInkSoft), Leading(7), TextPretty()}
	commentHeadingStyle   = []ApplyProp{M(0), Mt(4), TextSm(), FontSemibold(), TextColor(TokenInk)}
	commentListStyle      = []ApplyProp{M(0), Mt(2), Pl(5), ListDisc(), TextColor(TokenInkSoft), Leading(7)}
	codeBlockStyle        = []ApplyProp{
		M(0), Mt(2), Px(4), Py(3), RoundedLg(), BgColor(TokenSurfaceSoft), Border(), BorderColor(TokenEdgeFaint),
		FontMono(), TextSm(), Leading(6), WhitespacePreWrap(), WrapBreakWord(),
	}
)
