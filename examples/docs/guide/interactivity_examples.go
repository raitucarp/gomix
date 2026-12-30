package guide

// The interactivity guide's live examples. Each names a data object from
// interactivity/data and the state and methods it uses.

func disclosurePanel() IsComponent {
	toggle := actionButton("What is gomix?")
	Alpine(toggle).On("click", disclosureToggle).Bind("aria-expanded", disclosureOpen)
	answer := exampleBox(Text("A Go framework that builds web pages from typed Go: elements, styles, components and addons."))
	Alpine(answer).Show(disclosureOpen).Cloak().Transition().Attribute()
	return Alpine(controls(toggle, answer)).
		Data(disclosureData).
		OnEvent(AlpineKeydown().Key(AlpineKeyEscape).Window(), disclosureClose).
		OnEvent(AlpineClick().Outside(), disclosureClose)
}

func quantityStepper() IsComponent {
	decrease := actionButton("Fewer")
	Alpine(decrease).On("click", stepperDecrease).Bind("disabled", stepperAtMinimum)
	quantity := readout("1")
	Alpine(quantity).Text(stepperQuantity)
	increase := actionButton("More")
	Alpine(increase).On("click", stepperIncrease).Bind("disabled", stepperAtMaximum)
	return Alpine(controls(decrease, quantity, increase)).Data(stepperData)
}

func notificationBell() IsComponent {
	bell := readout("3 new")
	Alpine(bell).Data(bellData).Text(bellLabel)
	return bell
}

func notificationInbox() IsComponent {
	receive := actionButton("Receive one")
	Alpine(receive).On("click", inboxReceive)
	markRead := actionButton("Mark all read")
	Alpine(markRead).On("click", inboxMarkRead).Bind("disabled", inboxEmpty)
	return Alpine(controls(receive, markRead)).Data(inboxData)
}

func sharedNotifications() IsComponent {
	return controls(notificationBell(), notificationInbox())
}

func debouncedSearch() IsComponent {
	query := textField("Search the docs")
	Alpine(query).
		Model(searchQuery).
		OnEvent(AlpineInput().Debounce(400), searchRun).
		OnEvent(AlpineKeydown().Key(AlpineKeyEnter).Prevent(), searchRun)
	summary := readout("Nothing searched yet.")
	Alpine(summary).Text(searchSummary)
	return Alpine(controls(query, summary)).Data(searchData)
}
