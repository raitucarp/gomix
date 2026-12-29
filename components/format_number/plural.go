package formatnumber

// isOne reports whether locale uses the singular for a number written as
// integer and fraction digits: English, German and Spanish for exactly
// one, French and Portuguese for anything below two. Japanese and
// Indonesian have no plural.
func isOne(locale Locale, integer string, fraction string) bool {
	switch locale {
	case French, BrazilianPortuguese:
		return integer == "0" || integer == "1"
	case Japanese, Indonesian:
		return false
	}
	return integer == "1" && fraction == ""
}
