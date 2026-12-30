package addon

// routerDemoAddress is the address of a stop of the harbour walk.
type routerDemoAddress struct {
	Stop string `route:"stop"`
}

// routerDemoRoute is the page of each stop of the harbour walk.
var routerDemoRoute = NewRoute[routerDemoAddress]("/addons/router/walk/{stop}")

// harbourStop is one stop of the harbour walk, the router's demo.
type harbourStop struct {
	slug, name, text string
	icon             func() IsComponent
}

var harbourStops = []harbourStop{
	{"pier", "The pier", "Fishing boats come in at dawn. The gulls know the timetable better than anyone.", func() IsComponent { return LuAnchor() }},
	{"market", "The market", "Stalls of the morning's catch, bread from the bakery up the hill, and a coffee cart that never runs out.", func() IsComponent { return LuStore() }},
	{"ferry", "The ferry", "The little ferry crosses the bay every half hour; the view back to town is the best on the walk.", func() IsComponent { return LuShip() }},
}

func init() {
	for _, stop := range harbourStops {
		RegisterSubpage(DocumentationPage{
			Section: Addons,
			Slug:    "router/walk/" + stop.slug,
			Title:   "A harbour walk",
			Summary: "The router's demo: three pages that share everything but one card.",
			Content: func() IsComponent { return harbourWalk(stop) },
		})
	}
}

// harbourWalk is a stop of the walk. Every stop is the same page but for
// the card in its outlet, so the router swaps the card alone and the note
// above it keeps what the reader wrote.
func harbourWalk(stop harbourStop) IsComponent {
	return Content(
		Headline("A harbour walk"),
		Lead("Write a note, then walk to another stop. The router swaps only the card below, so the note stays as you left it."),
		Field(
			FieldLabel(Text("Notes for the walk")),
			Textarea().Name("harbour-notes").Placeholder("Bring a coat; the ferry is windy."),
		).Element().Style(harbourNotesStyle...),
		harbourStopLinks(stop),
		Router(harbourStopCard(stop)).Outlet("harbour-stop").Element(),
		ExternalLink("Back to the router", "/addons/router"),
	)
}

// harbourStopLinks are the links between the stops. They stay as the
// reader walks, and CurrentPage keeps the current one marked.
func harbourStopLinks(current harbourStop) *HtmlElement {
	links := Nav().Element().Aria("label", "Stops of the walk").Element().Style(harbourLinksStyle...)
	for _, stop := range harbourStops {
		link := routerDemoRoute.Link(routerDemoAddress{Stop: stop.slug}, Icon(stop.icon()).SizeSm(), Text(stop.name)).Style(harbourLinkStyle...)
		Router(link).CurrentPage()
		if stop.slug == current.slug {
			link.Aria("current", "page")
		}
		links.Children(link)
	}
	return links
}

// harbourStopCard is what changes from stop to stop. Its picture carries
// a transition name, so it moves between stops instead of fading.
func harbourStopCard(stop harbourStop) IsComponent {
	picture := Div(Icon(stop.icon()).SizeLg()).Element().Style(harbourPictureStyle...)
	Router(picture).TransitionName("harbour-picture")
	return Card(
		CardBody(
			picture,
			Div(
				H3(Text(stop.name)).Element().Style(harbourStopNameStyle...),
				P(Text(stop.text)),
			),
		).Element().Style(harbourStopBodyStyle...),
	).VariantOutline().Component().Mb(6)
}

var (
	harbourNotesStyle = []ApplyProp{Mb(6)}
	harbourLinksStyle = []ApplyProp{CssFlex(), FlexWrap(), Gap(2), Mb(4)}
	harbourLinkStyle  = []ApplyProp{
		InlineFlex(), ItemsCenter(), Gap(2), Px(3), Py(1.5), RoundedFull(), Border(), BorderColor(TokenEdgeFaint), NoUnderline(),
		TextSm(), FontMedium(), TextColor(TokenInkSoft), Hover(BorderColor(TokenEdge), TextColor(TokenInk)),
		Aria(SelectorParam("current=page"), BgColor(TokenPaletteSurfaceTint), BorderColor(TokenPaletteEdge), TextColor(TokenPaletteInk)),
	}
	harbourPictureStyle  = []ApplyProp{CssFlex(), ItemsCenter(), JustifyCenter(), W(16), H(16), MinW(16), RoundedXl(), BgColor(TokenPaletteSurfaceTint), TextColor(TokenPaletteInk)}
	harbourStopBodyStyle = []ApplyProp{CssFlex(), FlexRow(), ItemsStart(), Gap(4)}
	harbourStopNameStyle = []ApplyProp{TextLg(), FontSemibold(), Mb(1)}
)
