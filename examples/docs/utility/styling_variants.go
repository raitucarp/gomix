package utility

func stateVariants() IsComponent {
	button := []ApplyProp{
		Px(4), Py(2), RoundedMd(), Border(), BorderColor(TokenEdge), BgColor(TokenSurface),
		TransitionColors(), Duration(150),
		Hover(BgColor(TokenSurfaceTint)),
		Active(BgColor(TokenSurfaceStrong)),
		FocusVisible(OutlineSolid(), Outline(ValuePx(2)), OutlineOffset(ValuePx(2)), OutlineColor(TokenHalo)),
		Disabled(Opacity(Percent(50)), CursorNotAllowed()),
	}
	return Div(
		HtmlButton(Text("Hover, press or tab to me")).Element().Style(button...),
		HtmlButton(Text("Disabled")).Disabled().Element().Style(button...),
	).Element().Style(CssFlex(), FlexWrap(), Gap(3))
}

func responsiveRow() IsComponent {
	box := func(label string) IsElement {
		return Div(Text(label)).Element().Style(Px(4), Py(3), BgColor(TokenSurfaceTint), RoundedMd())
	}
	return Div(box("One"), box("Two"), box("Three")).Element().Style(
		CssGrid(), Gap(3),
		Md(GridCols(3)),
	)
}

func darkModeVariant() IsComponent {
	return Div(Text("Amber in a light scheme, indigo in a dark one.")).Element().Style(
		Px(5), Py(4), RoundedLg(),
		BgAmber(100), TextAmber(900),
		Dark(BgIndigoDark(100), TextIndigoDark(900)),
	)
}

func groupVariant() IsComponent {
	destination := func(name string) IsElement {
		return A(
			Span(Text(name)).Element().Style(FontMedium()),
			Span(Text("Book")).Element().Style(
				TextSm(), TextColor(TokenInkFaint),
				CssGroup(SelectorParam(":hover"), TextColor(TokenPaletteInk), Underline()),
			),
		).Href("#destinations").Element().Class("group").Style(
			CssFlex(), JustifyBetween(), Px(4), Py(3), NoUnderline(), TextColor(TokenInk),
			Border(), BorderColor(TokenEdge), RoundedMd(),
			Hover(BorderColor(TokenPaletteEdge)),
		)
	}
	return Div(destination("North Island"), destination("South Island")).Element().
		Id("destinations").Style(CssGrid(), Gap(2))
}

func structuralVariants() IsComponent {
	row := []ApplyProp{Px(3), Py(2), Even(BgColor(TokenSurfaceSoft)), First(RoundedTMd()), Last(RoundedBMd())}
	stops := Ul().Element().Style(Border(), BorderColor(TokenEdge), RoundedMd())
	for _, stop := range []string{"Harbour", "North Island", "Lighthouse Point", "South Island"} {
		stops.Children(Li(Text(stop)).Element().Style(row...))
	}

	question := Details(
		Summary(Text("When does the last ferry leave?")).Element().Style(CursorPointer(), FontMedium()),
		P(Text("At 21:30, every day of the week.")).Element().Style(Pt(2)),
	).Element().Style(Px(4), Py(3), RoundedMd(), Border(), BorderColor(TokenEdge), Open(BgColor(TokenSurfaceSoft), BorderColor(TokenEdgeStrong)))

	return Div(stops, question).Element().Style(CssGrid(), Gap(4), Md(GridCols(2)), ItemsStart())
}

func pseudoElementVariants() IsComponent {
	return Div(
		HtmlInput().Type(SearchInputType).Placeholder("Search the timetable").Element().Style(
			WFull(), Px(3), Py(2), RoundedMd(), Border(), BorderColor(TokenEdge), BgColor(TokenSurface),
			Placeholder(TextColor(TokenInkFaint), Italic()),
		),
		P(Text("Select this sentence to see its selection colour.")).Element().Style(
			Selection(BgAmber(300), TextAmber(950)),
		),
	).Element().Style(CssFlex(), FlexCol(), Gap(3))
}

// variantFamilies lists every variant, grouped by what it reacts to.
func variantFamilies() *HtmlElement {
	return DataTable(
		[]string{"Reacts to", "Variants"},
		[]string{"Pointer and focus", "Hover, Focus, FocusVisible, FocusWithin, Active, Visited, Target"},
		[]string{"Form state", "Disabled, Enabled, Checked, Indeterminate, Def, Required, Optional, Valid, Invalid, UserValid, UserInvalid, InRange, OutOfRange, PlaceholderShown, Autofill, ReadOnly"},
		[]string{"Position among siblings", "First, Last, Only, Odd, Even, FirstOfType, LastOfType, OnlyOfType, Nth, NthLast, NthOfType, NthLastOfType, Empty"},
		[]string{"Other elements", "CssGroup, Peer, Has, In, Not, Is, DirectChildren, AllDescendants, Inert"},
		[]string{"Attributes", "Open, AriaBusy, AriaChecked, AriaDisabled, AriaExpanded, AriaHidden, AriaPressed, AriaReadonly, AriaRequired, AriaSelected, Aria, CssData, Rtl, Ltr"},
		[]string{"Parts of an element", "Before, After, Placeholder, Selection, Marker, File, Backdrop, FirstLetter, FirstLine, DetailsContent"},
		[]string{"Screen width", "Sm, Md, Lg, Xl, TwoXl, MaxSm, MaxMd, MaxLg, MaxXl, Max2xl, Min, Max"},
		[]string{"Container width", "Container3xs to Container7xl, ContainerMax3xs to ContainerMax7xl, ContainerMin, ContainerMax"},
		[]string{"Reader preferences", "Dark, MotionSafe, MotionReduce, ContrastMore, ContrastLess, ForcedColors, InvertedColors"},
		[]string{"Device", "PointerFine, PointerCoarse, PointerNone, AnyPointerFine, AnyPointerCoarse, AnyPointerNone, Portrait, Landscape, Print, Noscript"},
		[]string{"Browser support and entry", "Supports, Starting"},
	)
}
