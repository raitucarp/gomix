package cafe

// menuPage lists each course and its dishes, with prices written in the
// page's language.
func menuPage(page *Page) IsComponent {
	courses := []IsComponent{siteHeader(page, menuPath), Heading(Translation(Messages.Menu())).Size3xl()}
	for _, course := range menu {
		courses = append(courses, courseSection(course, page.Language()))
	}
	return Stack(courses...).Gap(8)
}

// courseSection is a course's name and a card for each of its dishes.
func courseSection(course Course, language Language) IsComponent {
	cards := make([]IsComponent, len(course.Dishes))
	for index, dish := range course.Dishes {
		cards[index] = DishCard(dish, language)
	}
	return Box(
		Stack(
			Heading(Translation(course.Name)).SizeXl(),
			SimpleGrid(cards...).MinChildWidth(Rem(16)).Gap(4),
		).Gap(4),
	).AsSection()
}

// DishCard is a dish: its name, what it is and its price.
func DishCard(dish Dish, language Language) IsComponent {
	return Card(
		CardHeader(
			CardTitle(Translation(dish.Name)),
			CardDescription(Translation(dish.About)),
		),
		CardFooter(Badge(Translation(price(dish.Rupiah, language))).PaletteTeal()),
	)
}
