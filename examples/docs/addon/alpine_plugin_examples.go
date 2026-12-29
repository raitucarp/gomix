package addon

// The live examples of the Alpine page's plugin directives. The collapse,
// intersect, mask and anchor plugins are loaded on that page alone; the
// focus plugin, which x-trap needs, is loaded on every page of the site.

func collapsingPanel() IsComponent {
	toggle := labelledButton("Show the details")
	Alpine(toggle).On("click", disclosureToggle).Bind("aria-expanded", disclosureOpen)
	details := panel(Text("The panel's height animates open and closed."))
	Alpine(details).Show(disclosureOpen).Collapse().Duration("300ms").Attribute()
	return Alpine(row(toggle, details)).Data(disclosureData)
}

func maskedDateField() IsComponent {
	field := textField("Date: 31/12/2026")
	Alpine(field).Model(maskedDate).Mask("99/99/9999").Attribute()
	typed := readout("")
	Alpine(typed).Text(maskedDate)
	return Alpine(row(field, typed)).Data(maskedData)
}

func visibility() IsComponent {
	watched := panel(Text("This panel tells the readout whether it is in view."))
	Alpine(watched).
		Intersect(visibilityShow).Enter().Attribute().
		Intersect(visibilityHide).Leave().Attribute()
	state := readout("false")
	Alpine(state).Text(visibilityVisible)
	return Alpine(row(Span(Text("In view:")), state, watched)).Data(visibilityData)
}

func anchoredMenu() IsComponent {
	toggle := labelledButton("Open the menu")
	Alpine(toggle).Ref(anchorButton).On("click", disclosureToggle).Bind("aria-expanded", disclosureOpen)
	menu := panel(Text("This menu is placed below the button, and follows it."))
	menu.Style(WFit())
	Alpine(menu).Show(disclosureOpen).Anchor(anchorButton).BottomStart().Offset(6).Attribute()
	return Alpine(row(toggle, menu)).
		Data(disclosureData).
		OnEvent(AlpineClick().Outside(), disclosureClose)
}

func focusTrap() IsComponent {
	open := labelledButton("Open the form")
	Alpine(open).On("click", disclosureToggle)
	closeButton := labelledButton("Close")
	Alpine(closeButton).On("click", disclosureClose)
	form := panel(
		P(Text("Tab moves between these fields only, until you close the form.")),
		row(textField("First field"), textField("Second field"), closeButton),
	)
	Alpine(form).Show(disclosureOpen).Trap(disclosureOpen).Attribute()
	return Alpine(row(open, form)).
		Data(disclosureData).
		OnEvent(AlpineKeydown().Key(AlpineKeyEscape).Window(), disclosureClose)
}
