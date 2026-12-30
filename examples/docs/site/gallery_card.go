package site

// galleryCard is a card of a gallery: art painted with a blend of hues
// and an icon, the title and a summary, linking to a page.
func galleryCard(title string, summary string, address LocationPath, icon IsComponent, blend MotionBlend) IsComponent {
	art := Motion(Div(Icon(icon).Element().Style(galleryIconStyle...)).Element().Style(galleryArtStyle...)).
		BackdropMesh().Blend(blend)
	card := Card(
		CardMedia(art),
		cardText(CardTitle(Text(title)), CardDescription(Text(summary))),
	).VariantOutline()
	card.Element().Style(galleryCardStyle...)
	return Motion(A(card).Href(string(address)).Element().Aria("label", title).Element().Style(galleryLinkStyle...)).HoverLift()
}

// gallery lays cards out in as many columns as fit.
func gallery(cards ...IsComponent) IsComponent {
	return SimpleGrid(cards...).MinChildWidth(Rem(15)).Gap(5)
}

var (
	galleryLinkStyle = []ApplyProp{Block(), NoUnderline(), TextColor(TokenInk), RoundedXl(), HFull()}
	galleryCardStyle = []ApplyProp{HFull(), OverflowHidden(), Hover(BorderColor(TokenPaletteEdge))}
	galleryArtStyle  = []ApplyProp{CssFlex(), ItemsCenter(), JustifyCenter(), AspectVideo(), BgColor(TokenSurfaceSoft), BorderB(), BorderColor(TokenEdgeFaint)}
	galleryIconStyle = []ApplyProp{W(12), H(12), TextColor(TokenInk), Opacity(Number(0.8))}
)

// cardText is a card's header with room under it, for cards that hold
// nothing else.
func cardText(children ...IsComponent) IsComponent {
	header := CardHeader(children...)
	header.Element().Style(Pb(6))
	return header
}
