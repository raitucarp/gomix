package designsystem

// ferryCard is the card the examples style: a sailing with its times and
// two actions.
func ferryCard() *HtmlElement {
	return Card(
		CardHeader(
			CardTitle(Text("Harbour to Lighthouse Point")),
			CardDescription(Text("Every forty minutes from 07:40, weather permitting.")),
		),
		CardBody(Text("Bicycles travel free; dogs on a lead are welcome on deck.")),
		CardFooter(
			Button(Text("Book a crossing")).VariantSolid(),
			Button(Text("Timetable")).VariantOutline(),
		),
	).VariantOutline().Element()
}

// framed sets content on the page's surface, in its ink, the way a page
// in the design system would show it.
func framed(content ...IsElement) *HtmlElement {
	return Div(content...).Element().Style(BgColor(TokenSurface), TextColor(TokenInk), CssP(6), RoundedXl(), CssFlex(), FlexCol(), Gap(4))
}
