package expenses

// monthNavigation names the month shown, between links to the months
// before and after it, each written by the route.
func monthNavigation(month Month) IsComponent {
	return Stack(
		Button(LuChevronLeft(), Text(month.Previous().Title())).VariantGhost().AsLink(addressOf(month.Previous())),
		Heading(Text(month.Title())).Size2xl(),
		Button(Text(month.Next().Title()), LuChevronRight()).VariantGhost().AsLink(addressOf(month.Next())),
	).DirectionRow().JustifyBetween().AlignCenter()
}
