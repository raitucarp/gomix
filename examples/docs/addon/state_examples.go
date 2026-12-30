package addon

func stateCounter() IsComponent {
	count := StateNumber("count", 0)
	return State(Wrap(
		State(Button(Text("−")).VariantOutline()).OnClick(count.Subtract(1)),
		State(Badge().SizeLg()).Shows(count),
		State(Button(Text("+")).VariantOutline()).OnClick(count.Add(1)),
		State(Button(Text("Reset")).VariantGhost()).OnClick(count.Reset()),
	).Gap(3).AlignCenter()).Holds(count)
}

func stateDisclosure() IsComponent {
	open := StateFlag("open", false)
	return State(Stack(
		State(Button(Text("Opening hours")).VariantOutline()).
			OnClick(open.Toggle()).
			Follows(StateSetAttribute(StateItself(), "aria-expanded", open)),
		State(Card(CardBody(Text("Open every day from 8 in the morning to 6 in the evening.")))).
			Follows(open.Chooses(StateShow(StateItself()), StateHide(StateItself()))),
	).Gap(3).AlignStart()).Holds(open)
}

func stateBinding() IsComponent {
	name := StateText("name", "Ada Lovelace")
	return State(Stack(
		Field(
			FieldLabel(Text("Name on the badge")),
			State(Input().Name("badge-name")).Binds(name),
		),
		Card(CardBody(State(Heading().SizeLg()).Shows(name))).VariantOutline(),
	).Gap(4)).Holds(name)
}
