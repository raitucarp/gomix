package cafe

// samplePage stands for a page of the site in a language, at a path, for
// the documentation's previews.
type samplePage struct {
	language Language
	path     string
}

func (page samplePage) Languages() []Language { return languages }
func (page samplePage) Language() Language    { return page.language }

// AddressIn is the sample's path in another language.
func (page samplePage) AddressIn(language Language) string {
	if language == languages[0] {
		return page.path
	}
	return "/" + string(language) + page.path
}

// SampleSwitcher is the language switcher on the Indonesian menu.
func SampleSwitcher() IsComponent {
	return LanguageSwitcher(samplePage{language: LanguageIndonesian, path: menuPath})
}

// SampleDishes are one dish's card in each language, each part marked
// with its language so the documentation shows it in that language.
func SampleDishes() IsComponent {
	dish := menu[0].Dishes[0]
	cards := make([]IsComponent, len(languages))
	for index, language := range languages {
		card := DishCard(dish, language)
		card.Element().InLanguage(language)
		cards[index] = card
	}
	return SimpleGrid(cards...).MinChildWidth(Rem(14)).Gap(4)
}
