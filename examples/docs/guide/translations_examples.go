package guide

// basketLanguages and basketCounts are what the plural example shows: one
// message in seven languages, for the counts that tell their rules apart.
var (
	basketLanguages = []Language{LanguageEnglish, LanguageIndonesian, LanguageFrench, LanguageRussian, LanguagePolish, LanguageArabic, LanguageJapanese}
	basketCounts    = []int{0, 1, 2, 3, 5, 11, 21, 22}
	// componentLanguages are the languages the components example shows.
	componentLanguages = []Language{LanguageEnglish, LanguageIndonesian, LanguageArabic, LanguageJapanese}
)

func basketInSevenLanguages() IsComponent {
	cards := Div().Element().Style(CssGrid(), GridCols(1), Md(GridCols(2)), Xl(GridCols(3)), Gap(4))
	for _, language := range basketLanguages {
		lines := Ul().Element().Style(M(0), Ps(5), TextSm(), Leading(7))
		for _, count := range basketCounts {
			lines.Children(Li(Text(Messages.LoavesInBasket(count).In(language))))
		}
		card := Card(CardHeader(CardTitle(Text(language.Name()))), CardBody(lines)).VariantOutline()
		card.Element().InLanguage(language)
		cards.Children(card)
	}
	return cards
}

func greetingOnThisPage() IsComponent {
	return Div(
		P(Translation(Messages.Greeting("Ana"))),
		P(Translation(Messages.Greeting("Ana"))).Element().InLanguage(LanguageIndonesian),
	).Element().Style(CssFlex(), FlexCol(), Gap(1))
}

func componentsInFourLanguages() IsComponent {
	cards := Div().Element().Style(CssGrid(), GridCols(1), Md(GridCols(2)), Gap(4))
	for _, language := range componentLanguages {
		fields := Stack(
			FileUpload(FileUploadDropzone(), FileUploadItemGroup()).Name("attachments-"+string(language)).MaximumFiles(3),
			PasswordInput().Name("password-"+string(language)).AutoCompleteNewPassword().Strength(),
		).Gap(4)
		card := Card(CardHeader(CardTitle(Text(language.Name()))), CardBody(fields)).VariantOutline()
		card.Element().InLanguage(language)
		cards.Children(card)
	}
	return cards
}
