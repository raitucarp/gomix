package guide

func imagesAndFigures() IsComponent {
	return Div(
		Figure(
			Img(nil).Src(harbourDayImage).Alt("A lighthouse at the end of a harbour wall").Width(320).Height(180).Loading(LoadingLazy),
			FigCaption(Text("Img, with its size and lazy loading")),
		),
		Figure(
			Picture(
				Source().Media("(prefers-color-scheme: dark)").SrcSet(harbourNightImage),
				Img(nil).Src(harbourDayImage).Alt("The harbour, by night when the page is dark").Width(320).Height(180),
			),
			FigCaption(Text("Picture: the night drawing in dark mode")),
		),
	).Element().Style(CssFlex(), FlexWrap(), Gap(6), TextSm(), TextColor(TokenFgMuted))
}

func videoAndFrame() IsComponent {
	return Div(
		Video().Controls().Preload(VideoPreloadNone).Poster(harbourDayImage).Width(320).Height(180),
		Iframe().
			SrcDoc(P(Text("This paragraph is a whole document, shown inside the frame."))).
			Width(320).Height(80).
			Element().Title("A document embedded with SrcDoc").Style(Border(), BorderColor(TokenBorder), RoundedMd()),
	).Element().Style(CssFlex(), FlexWrap(), ItemsStart(), Gap(6))
}

func embeddedSvg() IsComponent {
	compass, err := SvgString(compassDrawing)
	if err != nil {
		panic("the compass drawing is not SVG: " + err.Error())
	}
	return compass.Element().Style(W(16), H(16), TextColor(TokenPaletteFg))
}
