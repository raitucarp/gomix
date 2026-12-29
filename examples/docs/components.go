package main

func AppLayout() IsComponent {
	return Div(Slot())
}

type DropdownData struct {
	Open bool `json:"open"`
}

func ComponentContent(page *Page) IsComponent {
	return Div(

		Alpine(
			Div(
				Alpine(
					HtmlButton(HtmlText("Toggle Dropdown")),
				).On("click", "open = ! open"),

				Alpine(
					Div(HtmlText("Dropdown Contents...")),
				).Show("open"),
			),
		).Data(&DropdownData{Open: false}),

		Accordion(
			AccordionItem(
				Div(HtmlText("baraya")),
				Div(HtmlText("Content 1")),
			),
			AccordionItem(
				Div(HtmlText("baraya2")),
				Div(HtmlText("Content 2")),
			),
			AccordionItem(
				Div(HtmlText("babaa 3")),
				Div(HtmlText("Content 3")),
			),
		),
	)

}

func ComponentsGallery(page *Page) IsComponent {
	return Div(HtmlText("Component Gallery"))
}

func ComponentsLayout(page *Page) IsComponent {
	return HStack(
		Sidebar(),
		Main(
			Slot(),
		).
			Element().
			Style(FlexBy(Number(1))),
	).
		Component().
		PBy(Rem(.8)).
		GapBy(Rem(0.5)).
		WFull().
		HScreen().
		JustifyCenter()
}

func HomeLayout(page *Page) IsComponent {
	return Div(Slot())
}

func TutorialPage(page *Page) IsComponent {
	return Div(
		HtmlText("tutorial"),
	)
}

func NotFoundContent(page *Page) IsComponent {
	return Div(
		HtmlText("Custom 404 Page Not Found"),
	)
}
