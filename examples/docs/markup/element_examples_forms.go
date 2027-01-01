package markup

// The examples of the form elements, one per element page.

func formElement() IsComponent {
	return HtmlForm(
		Label(Text("Email")).For("subscribe-email"),
		HtmlInput().TypeEmail().Name("email").Required().Element().Id("subscribe-email"),
		HtmlButton(Text("Subscribe")).TypeSubmit(),
	).Action("/subscribe").MethodPost().Element().Style(CssFlex(), FlexWrap(), ItemsCenter(), Gap(3))
}

func inputElement() IsComponent {
	return Div(
		HtmlInput().TypeEmail().Name("email").Placeholder("you@example.com").AutoCompleteEmail().Required(),
		HtmlInput().TypeNumber().Name("passengers").Min("1").Max("8").Step(1).Value("2"),
		HtmlInput().TypeFile().Name("photo").Accept(InputImage),
		HtmlInput().TypeCheckbox().Name("meals").Checked(),
	).Element().Style(CssFlex(), FlexWrap(), ItemsCenter(), Gap(3))
}

func textAreaElement() IsComponent {
	return TextArea().Name("message").Rows(3).Cols(40).MaxLength(500).Placeholder("Anything we should know?")
}

func selectElement() IsComponent {
	return HtmlSelect(
		Option(Text("Monthly")).Value("monthly"),
		Option(Text("Yearly")).Value("yearly").Selected(),
	).Name("plan").Required()
}

func optionElement() IsComponent {
	return HtmlSelect(
		Option(Text("Choose a port")).Value("").Disabled(),
		Option(Text("Portsmouth")).Value("portsmouth").Selected(),
		Option(Text("Ryde")).Value("ryde"),
	).Name("port")
}

func optGroupElement() IsComponent {
	return HtmlSelect(
		OptGroup(Option(Text("Portsmouth")), Option(Text("Southampton"))).Label("Mainland"),
		OptGroup(Option(Text("Ryde")), Option(Text("Cowes"))).Label("Island"),
	).Name("port")
}

func dataListElement() IsComponent {
	return Div(
		HtmlInput().TypeText().Name("port").List("ports"),
		HtmlDataList(Option(Text("Portsmouth")), Option(Text("Ryde")), Option(Text("Cowes"))).Element().Id("ports"),
	)
}

func buttonElement() IsComponent {
	return Div(
		HtmlButton(Text("Save")).TypeSubmit(),
		HtmlButton(Text("Clear")).TypeReset(),
		HtmlButton(Text("Help")).TypeButton().PopoverTarget("button-help"),
		Div(Text("Ask at the harbour office.")).Element().Id("button-help").Popover(),
	).Element().Style(CssFlex(), Gap(3))
}

func labelElement() IsComponent {
	return Div(
		Label(Text("Your name")).For("label-name"),
		HtmlInput().TypeText().Name("name").Element().Id("label-name"),
	).Element().Style(CssFlex(), ItemsCenter(), Gap(3))
}

func fieldSetElement() IsComponent {
	return FieldSet(
		Legend(Text("Cabin")),
		Label(HtmlInput().TypeRadio().Name("cabin").Value("inside")).Element().Children(Text(" Inside")),
		Label(HtmlInput().TypeRadio().Name("cabin").Value("window")).Element().Children(Text(" Window")),
	).Name("cabin")
}

func legendElement() IsComponent {
	return FieldSet(
		Legend(Text("Meals")),
		Label(HtmlInput().TypeCheckbox().Name("breakfast")).Element().Children(Text(" Breakfast")),
	)
}

func outputElement() IsComponent {
	return P(Text("Total: "), Output(Text("£18")).For("passengers").Name("total"))
}

func meterElement() IsComponent {
	return P(Text("Seats taken "), HtmlMeter(Text("6 of 8")).Min(0).Max(8).Low(2).High(7).Optimum(4).Value(6))
}

func progressElement() IsComponent {
	return P(Text("Upload "), HtmlProgress(Text("70%")).Max(100).Value(70))
}
