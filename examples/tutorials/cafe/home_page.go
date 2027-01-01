package cafe

// homePage greets the reader, says how many dishes there are today, and
// when and where the café is open. Every phrase is said in the page's
// language; DishesToday picks the plural form that language uses.
func homePage(page *Page) IsComponent {
	return Stack(
		siteHeader(page, homePath),
		Stack(
			Heading(Translation(Messages.Welcome())).Size3xl(),
			StyledText(Translation(Messages.Introduction())).SizeLarge(),
			Badge(Translation(Messages.DishesToday(dishCount()))).PaletteTeal(),
			Button(Translation(Messages.SeeTheMenu()), LuArrowRight()).AsLink(menuPath).PaletteTeal(),
		).Gap(4).AlignStart(),
		SimpleGrid(
			Card(
				CardHeader(CardTitle(Translation(Messages.OpeningHours()))),
				CardBody(Translation(Messages.EveryDay("06:00", "14:00"))),
			),
			Card(
				CardHeader(CardTitle(Translation(Messages.FindUs()))),
				CardBody(Text("Jalan Sosrowijayan 12, Yogyakarta")),
			),
		).MinChildWidth(Rem(16)).Gap(4),
	).Gap(8)
}
