package site

// GalleryCard is a card of a gallery: the page's picture, the title and a
// summary, linking to the page. A page with no picture yet shows its icon
// on a blend of hues instead.
func GalleryCard[Said Words](title Said, summary Said, address LocationPath, icon IsComponent, blend MotionBlend) IsComponent {
	card := Card(
		CardMedia(galleryArt(address, icon, blend)),
		cardText(CardTitle(written(Span(said(title)).Element(), title)), CardDescription(written(Span(said(summary)).Element(), summary))),
	).VariantOutline()
	card.Element().Style(galleryCardStyle...)
	return Motion(labelled(A(card).Href(string(address)).Element(), title).Style(galleryLinkStyle...)).HoverLift()
}

// SectionGalleryCard is a gallery card of a page of section: a page with no
// picture yet shows the section's icon on the section's blend.
func SectionGalleryCard(section SiteSection, title string, summary string, address LocationPath) IsComponent {
	return GalleryCard(title, summary, address, sectionIcon(section), sectionBlend(section))
}

// galleryArt is the picture at the top of a gallery card.
func galleryArt(address LocationPath, icon IsComponent, blend MotionBlend) IsComponent {
	if tile, found := illustrationOf(address); found {
		return Div(illustration(tile)).Element().Style(galleryPictureStyle...)
	}
	return Motion(Div(Icon(icon).Element().Style(galleryIconStyle...)).Element().Style(galleryArtStyle...)).
		BackdropMesh().Blend(blend)
}

// Gallery lays cards out in as many columns as fit.
func Gallery(cards ...IsComponent) IsComponent {
	return SimpleGrid(cards...).MinChildWidth(Rem(15)).Gap(5)
}

var (
	galleryLinkStyle    = []ApplyProp{Block(), NoUnderline(), TextColor(TokenInk), RoundedXl(), HFull()}
	galleryCardStyle    = []ApplyProp{HFull(), OverflowHidden(), Hover(BorderColor(TokenPaletteEdge))}
	galleryArtStyle     = []ApplyProp{CssFlex(), ItemsCenter(), JustifyCenter(), AspectVideo(), BgColor(TokenSurfaceSoft), BorderB(), BorderColor(TokenEdgeFaint)}
	galleryPictureStyle = []ApplyProp{BorderB(), BorderColor(TokenEdgeFaint)}
	galleryIconStyle    = []ApplyProp{W(12), H(12), TextColor(TokenInk), Opacity(Number(0.8))}
)

// cardText is a card's header with room under it, for cards that hold
// nothing else.
func cardText(children ...IsComponent) IsComponent {
	header := CardHeader(children...)
	header.Element().Style(Pb(6))
	return header
}
