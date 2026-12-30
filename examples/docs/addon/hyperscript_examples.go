package addon

func hyperscriptDisable() IsComponent {
	once := labelledButton("Disable me")
	once.AddAttribute("_", HyperScriptString(
		HyperScriptOn(HyperScriptEventClick).Command(HyperScriptAdd(HyperScriptAttribute().Disabled())),
	))
	return row(once)
}

func hyperscriptTarget() IsComponent {
	choose := labelledButton("Select the card")
	choose.AddAttribute("_", HyperScriptString(
		HyperScriptOn(HyperScriptEventClick).Command(
			HyperScriptAdd(HyperScriptAttribute().Data("data-selected")).To(HyperScriptId(hyperscriptCardId)),
		),
	))
	card := panel(Text("This card is selected by the button."))
	card.Id(hyperscriptCardId)
	return row(choose, card)
}

func hyperscriptCount() IsComponent {
	third := labelledButton("Click me three times")
	third.AddAttribute("_", HyperScriptString(
		HyperScriptOn(HyperScriptEventClick).Count(3).Command(HyperScriptAdd(HyperScriptAttribute().Disabled())),
	))
	return row(third)
}

func hyperscriptDebounce() IsComponent {
	name := textField("Type, then pause")
	name.AddAttribute("_", HyperScriptString(
		HyperScriptOn(HyperScriptEventInput).DebouncedAt(HyperScriptTimeMilliseconds(500)).Command(
			HyperScriptAdd(HyperScriptAttribute().Data("data-selected")).To(HyperScriptId(hyperscriptTypedId)),
		),
	))
	typed := panel(Text("Selected half a second after you stop typing."))
	typed.Id(hyperscriptTypedId)
	return row(name, typed)
}
