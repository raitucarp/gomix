package markup

// The examples of the media elements, one per element page.

func imgElement() IsComponent {
	return Img().Src(harbourDayImage).Alt("A lighthouse at the end of a harbour wall").
		Width(320).Height(180).LoadingLazy().DecodingAsync()
}

func pictureElement() IsComponent {
	return Picture(
		Source().Media(Media().PrefersDark()).SrcSet(Sources().Density(harbourNightImage, 1)),
		Img().Src(harbourDayImage).Alt("The harbour, by night when the page is dark").Width(320).Height(180),
	)
}

func sourceElement() IsComponent {
	return Picture(
		Source().Media(Media().MinimumWidth(Rem(48))).SrcSet(Sources().Density(harbourNightImage, 1)).Width(320).Height(180),
		Img().Src(harbourDayImage).Alt("The harbour; at night on wide screens").Width(320).Height(180),
	)
}

func videoElement() IsComponent {
	return Video().Controls().PreloadNone().Poster(harbourDayImage).Width(320).Height(180).PlaysInline()
}

func audioElement() IsComponent {
	return Audio(Text("Your browser cannot play audio.")).Controls().PreloadNone()
}

func trackElement() IsComponent {
	return Video(
		Track().KindCaptions().Src("/captions/harbour.vtt").SrcLang(LangEnglish).Label("English").Default(),
	).Controls().Width(320).Height(180).Poster(harbourDayImage)
}

func iframeElement() IsComponent {
	return Iframe().
		SrcDoc(P(Text("This paragraph is a whole document, shown inside the frame."))).
		Width(320).Height(80).LoadingLazy().
		Element().Title("A document embedded with SrcDoc")
}

func objectElement() IsComponent {
	return Object(Text("The harbour drawing")).Data(harbourDayImage).TypeSVG().Width(240).Height(135)
}

func paramElement() IsComponent {
	return Object(Text("The harbour drawing")).Data(harbourDayImage).TypeSVG().Width(240).Height(135).
		Element().Children(Param().Name("background").Value("transparent"))
}

func canvasElement() IsComponent {
	return Canvas("A chart of crossings, drawn by a script").Width(320).Height(120).
		Element().Style(Border(), BorderColor(TokenEdge), RoundedMd())
}

func mapElement() IsComponent {
	return Div(
		Img().Src(harbourDayImage).Alt("The harbour").Width(320).Height(180).UseMap("#harbour-map"),
		Map(
			Area().ShapeRect().Coords(0, 0, 160, 180).Href("/elements/media").Alt("The lighthouse"),
		).Name("harbour-map"),
	)
}

func areaElement() IsComponent {
	return Map(
		Area().ShapeCircle().Coords(80, 90, 40).Href("/elements/media").Alt("The lighthouse"),
		Area().ShapeRect().Coords(160, 0, 320, 180).Href("/elements/").Alt("The sea"),
	).Name("harbour-areas")
}
