package cafe

// Dish is a dish on the menu: its name and what it is, as phrases, which
// each page says in its own language, and its price in rupiah.
type Dish struct {
	Name, About LanguagePhrase
	Rupiah      int
}

// Course is a part of the menu, such as the drinks, and its dishes.
type Course struct {
	Name   LanguagePhrase
	Dishes []Dish
}

// menu is what the café serves.
var menu = []Course{
	{Name: Messages.Plates(), Dishes: []Dish{
		{Name: Messages.Gudeg(), About: Messages.GudegAbout(), Rupiah: 28000},
		{Name: Messages.FriedRice(), About: Messages.FriedRiceAbout(), Rupiah: 25000},
		{Name: Messages.ChickenPorridge(), About: Messages.ChickenPorridgeAbout(), Rupiah: 18000},
	}},
	{Name: Messages.Drinks(), Dishes: []Dish{
		{Name: Messages.CharcoalCoffee(), About: Messages.CharcoalCoffeeAbout(), Rupiah: 12000},
		{Name: Messages.SweetTea(), About: Messages.SweetTeaAbout(), Rupiah: 6000},
	}},
	{Name: Messages.Sweets(), Dishes: []Dish{
		{Name: Messages.Klepon(), About: Messages.KleponAbout(), Rupiah: 10000},
	}},
}

// dishCount is how many dishes the menu has.
func dishCount() int {
	count := 0
	for _, course := range menu {
		count += len(course.Dishes)
	}
	return count
}
