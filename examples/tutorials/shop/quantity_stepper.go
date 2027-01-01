package shop

// quantityStepper is a number field for the line's quantity, between a
// button for one fewer and one for one more.
//
// The field is a real form field, named for the product: without script
// it is typed into and sent like any other. Its label is read by screen
// readers only (VisuallyHidden); the card's title says the rest. Binds keeps it and the value
// in step both ways. The buttons change the value, and If keeps it
// between nothing and mostOfOne; the field follows.
func quantityStepper(line BasketLine) IsComponent {
	quantity := line.Quantity
	fewer := IconButton("One fewer "+line.Product.Name, LuMinus()).VariantOutline().SizeSmall()
	more := IconButton("One more "+line.Product.Name, LuPlus()).VariantOutline().SizeSmall()
	field := Input().TypeNumber().Name(line.Product.Field()).SizeSmall()
	return Stack(
		State(fewer).OnClick(HyperScriptIf(quantity.Value().IsGreaterThan(HyperScriptNumber(0)), quantity.Subtract(1))),
		Field(FieldLabel(VisuallyHidden(Text("How many of "+line.Product.Name))), State(field.Component().W(16)).Binds(quantity)),
		State(more).OnClick(HyperScriptIf(quantity.Value().IsLessThan(HyperScriptNumber(mostOfOne)), quantity.Add(1))),
	).DirectionRow().Gap(2).AlignCenter()
}
