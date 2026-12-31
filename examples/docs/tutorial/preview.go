package tutorial

// preview shows a component of a tutorial live on the page, framed so it
// stands apart from the text around it.
func preview(component IsComponent) *HtmlElement {
	return Div(component).Element().Style(
		Px(6), Py(6), Mb(6),
		Border(), BorderColor(TokenEdge), RoundedLg(),
		BgColor(TokenSurfaceSoft),
	)
}
