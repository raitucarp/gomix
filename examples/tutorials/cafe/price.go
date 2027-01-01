package cafe

import (
	"golang.org/x/text/language"
	"golang.org/x/text/message"
	"golang.org/x/text/number"
)

// price is what a dish costs, as the language writes it: the number with
// the language's own separators, 28,000 in English and 28.000 in
// Indonesian, put in the language's message, which says where the
// currency goes.
func price(rupiah int, in Language) LanguagePhrase {
	printer := message.NewPrinter(language.Make(string(in)))
	return Messages.Price(printer.Sprint(number.Decimal(rupiah)))
}
