package addon

// The live examples of the Alpine.js page. Each names a data object from
// alpine/data and the state and methods it uses; the behaviour is in the
// JavaScript file.

func counter() IsComponent {
	count := readout("0")
	Alpine(count).Text(counterCount)
	add := button("Add one")
	Alpine(add).On("click", counterIncrement)
	reset := button("Reset")
	Alpine(reset).OnEvent(AlpineClick(), counterReset)
	return Alpine(row(add, reset, count)).Data(counterData)
}

func greeting() IsComponent {
	name := field("Your name")
	Alpine(name).Model(greetingName)
	sentence := readout("Type your name.")
	Alpine(sentence).Text(greetingSentence)
	return Alpine(row(name, sentence)).Data(greetingData)
}

func disclosure() IsComponent {
	toggle := button("Show the details")
	Alpine(toggle).On("click", disclosureToggle).Bind("aria-expanded", disclosureOpen)
	details := panel(Text("Click outside this example, or press Escape, to close the panel."))
	Alpine(details).Show(disclosureOpen).Cloak().Transition().Attribute()
	return Alpine(row(toggle, details)).
		Data(disclosureData).
		OnEvent(AlpineClick().Outside(), disclosureClose).
		OnEvent(AlpineKeydown().Key(AlpineKeyEscape).Window(), disclosureClose)
}

func fruitList() IsComponent {
	fruit := Li().Element()
	Alpine(fruit).Text(fruitName)
	fruits := Template(fruit).Element()
	Alpine(fruits).For().VariableName(fruitName).IndexName(fruitNumber).In(fruitsList).Attribute().Key(fruitName)
	add := button("Add a fruit")
	Alpine(add).On("click", fruitsAdd).Bind("disabled", fruitsFull)
	return Alpine(row(add, panel(Ul(fruits)))).Data(fruitsData)
}

func sharedCart() IsComponent {
	addShirt := button("Add a shirt")
	Alpine(addShirt).Data(cartButtonData).On("click", cartButtonAdd)
	addHat := button("Add a hat")
	Alpine(addHat).Data(cartButtonData).On("click", cartButtonAdd)
	items := readout("0")
	Alpine(items).Data(cartBadgeData).Text(cartBadgeItems)
	return row(addShirt, addHat, Span(Text("In the cart:")), items)
}

func pressable() IsComponent {
	mute := button("Mute")
	Alpine(mute).BindObject(toggleBinding)
	state := readout("false")
	Alpine(state).Text(togglePressed)
	return Alpine(row(mute, Span(Text("Pressed:")), state)).Data(toggleData)
}

func eventNames() IsComponent {
	events := []AlpineEvent{
		AlpineClick(),
		AlpineClick().Outside(),
		AlpineKeydown().Key(AlpineKeyEscape).Window(),
		AlpineSubmit().Prevent(),
		AlpineInput().Debounce(300),
		AlpineScroll().Window().Throttle(100),
		AlpineClick().Once(),
	}
	names := Ul().Element().Style(Flex(), FlexCol(), Gap(2))
	for _, event := range events {
		names.Children(Li(InlineCode("@" + event.String())))
	}
	return names
}
