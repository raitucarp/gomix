package element

// AutoCapitalize is how text typed into an element is capitalised on
// virtual keyboards.
type AutoCapitalize string

const (
	AutoCapitalizeNone       AutoCapitalize = "none"
	AutoCapitalizeSentences  AutoCapitalize = "sentences"
	AutoCapitalizeWords      AutoCapitalize = "words"
	AutoCapitalizeCharacters AutoCapitalize = "characters"
)
