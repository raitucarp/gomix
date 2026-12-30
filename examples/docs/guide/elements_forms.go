package guide

func signUpForm() IsComponent {
	control := []ApplyProp{Px(3), Py(2), Border(), BorderColor(TokenBorder), RoundedMd(), BgColor(TokenBg), TextColor(TokenFg)}

	name := HtmlInput().Type(TextInputType).Name("name").AutoComplete(InputAutoCompleteName).Required().
		Element().Id("signup-name").Style(control...)
	email := HtmlInput().Type(EmailInputType).Name("email").Placeholder("you@example.com").AutoComplete(InputAutoCompleteEmail).Required().
		Element().Id("signup-email").Style(control...)
	plan := HtmlSelect(
		Option(Text("Monthly")).Value("monthly"),
		Option(Text("Yearly, two months free")).Value("yearly").Selected(),
	).Name("plan").Element().Id("signup-plan").Style(control...)
	message := TextArea().Name("message").Rows(3).Placeholder("Anything we should know?").
		Element().Id("signup-message").Style(control...)
	send := HtmlButton(Text("Sign up")).Type(HtmlButtonTypeSubmit).Element().Style(
		JustifySelfStart(), Px(4), Py(2), RoundedMd(),
		BgColor(TokenPaletteSolid), TextColor(TokenPaletteContrast),
	)

	return Form().Action("/guides/elements").Method(GetFormMethod).Element().Children(
		Label(Text("Name")).For("signup-name"), name,
		Label(Text("Email")).For("signup-email"), email,
		Label(Text("Plan")).For("signup-plan"), plan,
		Label(Text("Message")).For("signup-message"), message,
		Span(), send,
	).Style(CssGrid(), Gap(3), ItemsCenter(), Md(GridColsBy(Literal("8rem 1fr"))))
}

func choicesAndRanges() IsComponent {
	cabin := FieldSet(
		Legend(Text("Cabin")),
		Label(HtmlInput().Type(RadioInputType).Name("cabin").Value("inside").Checked()).Element().Children(Text(" Inside")),
		Label(HtmlInput().Type(RadioInputType).Name("cabin").Value("window")).Element().Children(Text(" Window")),
		Label(HtmlInput().Type(CheckboxInputType).Name("meals").Value("included")).Element().Children(Text(" Meals included")),
	).Element().Style(CssFlex(), FlexWrap(), Gap(4), Px(4), Py(3), Border(), BorderColor(TokenBorder), RoundedMd())

	passengers := HtmlInput().Type(RangeInputType).Name("passengers").Max(FormMinMaxValue(8)).Value("2").
		Element().Id("passengers")

	return Div(
		cabin,
		Div(Label(Text("Passengers")).For("passengers"), passengers).Element().Style(CssFlex(), ItemsCenter(), Gap(3)),
		Div(Text("Seats taken "), HtmlMeter(Text("6 of 8")).Min(0).Max(8).High(7).Value(6)),
		Div(Text("Upload "), HtmlProgress(Text("70%")).Max(100).Value(70)),
	).Element().Style(CssFlex(), FlexCol(), Gap(4))
}

func interactiveElements() IsComponent {
	faq := func(question string, answer string) IsElement {
		return Details(Summary(Text(question)), P(Text(answer))).Name("ferry-questions")
	}
	help := Div(Text("Ask at the harbour office, or call 0800 123 456.")).Element().
		Id("help-popover").Popover().
		Style(Px(4), Py(3), RoundedMd(), Border(), BorderColor(TokenBorder), BgColor(TokenBgPanel))

	return Div(
		faq("Can I take a bicycle?", "Yes, bicycles travel free on every crossing."),
		faq("Are dogs allowed?", "Dogs on a lead are welcome on the open deck."),
		HtmlButton(Text("Need help?")).PopoverTarget("help-popover").Element().Style(
			JustifySelfStart(), Px(3), Py(1), RoundedMd(), Border(), BorderColor(TokenBorder),
		),
		help,
	).Element().Style(CssGrid(), Gap(3))
}
