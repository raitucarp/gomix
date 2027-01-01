package site

// notFoundGuesses holds the pages the missing address most likely meant.
// One file answers every missing address, so the page cannot know the
// address when it is generated: notFoundScript loads the search's list of
// pages, compares the address with them in the browser and lists up to
// three, each a copy of the template's entry. It stays hidden until it
// has a guess.
func notFoundGuesses() IsComponent {
	guesses := Div(
		Div(
			P(Translation(SiteMessages.DidYouMean())).Element().Style(notFoundGuessesTitleStyle...),
			Ul().Element().Style(notFoundGuessListStyle...),
			Template(Li(A(
				Span().Element().Style(notFoundGuessTitleStyle...),
				Span().Element().Style(notFoundGuessAddressStyle...),
			).Element().Style(notFoundGuessStyle...))),
		).Element().Style(notFoundGuessesStyle...),
	).Element().Style(MaxWFull())
	guesses.AddAttributeBool("hidden")
	guesses.AddAttribute(notFoundGuessesAttribute, searchListAddress)
	return guesses
}

// notFoundGuessesAttribute marks the guesses for notFoundScript and holds
// the address of the search's list of pages.
const notFoundGuessesAttribute = "data-not-found-guesses"

var (
	notFoundGuessesStyle      = []ApplyProp{CssFlex(), FlexCol(), Gap(2)}
	notFoundGuessesTitleStyle = []ApplyProp{M(0), TextSm(), FontSemibold(), TextColor(TokenInkSoft)}
	notFoundGuessListStyle    = []ApplyProp{ListNone(), M(0), CssP(0), CssFlex(), FlexCol(), Gap(1)}
	notFoundGuessStyle        = []ApplyProp{CssFlex(), ItemsBaseline(), Gap(2), MinW(0), NoUnderline(), Hover(Underline())}
	notFoundGuessTitleStyle   = []ApplyProp{FontMedium(), TextColor(TokenPaletteInk), WhitespaceNowrap()}
	notFoundGuessAddressStyle = []ApplyProp{MinW(0), FontMono(), TextXs(), TextColor(TokenInkFaint), Truncate()}
)
