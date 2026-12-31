package i18n

import "golang.org/x/text/feature/plural"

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

// categoryOfForm names each form the CLDR plural rules choose.
var categoryOfForm = map[plural.Form]PluralCategory{
	plural.Zero: PluralZero, plural.One: PluralOne, plural.Two: PluralTwo,
	plural.Few: PluralFew, plural.Many: PluralMany, plural.Other: PluralOther,
}

// Plural is the form the language takes for a whole number, after the
// CLDR's cardinal plural rules.
func (language Language) Plural(count int) PluralCategory {
	if count < 0 {
		count = -count
	}
	category, known := categoryOfForm[plural.Cardinal.MatchPlural(language.tag(), count, 0, 0, 0, 0)]
	if !known {
		return PluralOther
	}
	return category
}
