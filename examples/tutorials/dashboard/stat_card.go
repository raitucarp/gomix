package dashboard

// StatCard shows one figure and how it changed.
func StatCard(stat Stat) IsComponent {
	change := fallingStyle
	if stat.Rising {
		change = risingStyle
	}
	return Div(
		P(Text(stat.Label)).Element().Style(statLabelStyle...),
		P(Text(stat.Value)).Element().Style(statValueStyle...),
		P(Text(stat.Change)).Element().Style(change...),
	).Element().Style(panelStyle...)
}
