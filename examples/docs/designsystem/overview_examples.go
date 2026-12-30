package designsystem

func sideBySide() IsComponent {
	return Div(
		framed(ferryCard()),
		Harbour.Apply(framed(ferryCard())),
	).Element().Style(CssGrid(), GridCols(1), Md(GridCols(2)), Gap(4))
}
