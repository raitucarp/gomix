package designsystem

func pillButton() IsComponent {
	return Harbour.Apply(framed(
		Div(
			Button(Text("Book a crossing")).Variant("pill"),
			Button(Text("Book a crossing")).Variant("pill").Palette("sand"),
			Button(Text("Timetable")).VariantOutline(),
		).Element().Style(CssFlex(), FlexWrap(), Gap(3)),
		Card(CardBody(Text("Ferries run on Sundays from Easter to October."))).VariantOutline(),
	))
}
