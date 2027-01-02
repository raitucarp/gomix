package i18n

// PluralCategory is a form a message takes for a count, as the Unicode
// CLDR names them. English has one and other; Arabic has all six;
// Indonesian has only other.
type PluralCategory string

const (
	PluralZero  PluralCategory = "zero"
	PluralOne   PluralCategory = "one"
	PluralTwo   PluralCategory = "two"
	PluralFew   PluralCategory = "few"
	PluralMany  PluralCategory = "many"
	PluralOther PluralCategory = "other"
)

// pluralCategories are the categories a catalog accepts in a message.
var pluralCategories = map[PluralCategory]bool{
	PluralZero: true, PluralOne: true, PluralTwo: true, PluralFew: true, PluralMany: true, PluralOther: true,
}

// Plural is the form the language takes for a whole number, after the
// Unicode CLDR's cardinal plural rules.
func (language Language) Plural(count int) PluralCategory {
	return language.pluralRule()(wholeNumberOperands(count))
}
