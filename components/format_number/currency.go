package formatnumber

import "unicode"

// Currency is an ISO 4217 currency code, such as "USD". Any code is
// accepted: one the server has no symbol for is written as its code.
type Currency string

// Common currencies.
const (
	UnitedStatesDollar Currency = "USD"
	Euro               Currency = "EUR"
	PoundSterling      Currency = "GBP"
	JapaneseYen        Currency = "JPY"
	ChineseYuan        Currency = "CNY"
	IndianRupee        Currency = "INR"
	IndonesianRupiah   Currency = "IDR"
	SouthKoreanWon     Currency = "KRW"
	BrazilianReal      Currency = "BRL"
	SwissFranc         Currency = "CHF"
	CanadianDollar     Currency = "CAD"
	AustralianDollar   Currency = "AUD"
)

// CurrencyDisplay is how the currency is shown.
type CurrencyDisplay string

const (
	// CurrencyDisplaySymbol shows the locale's symbol, such as US$ or $.
	CurrencyDisplaySymbol CurrencyDisplay = "symbol"
	// CurrencyDisplayNarrowSymbol shows the shortest symbol, such as $.
	CurrencyDisplayNarrowSymbol CurrencyDisplay = "narrowSymbol"
	// CurrencyDisplayCode shows the ISO code, such as USD.
	CurrencyDisplayCode CurrencyDisplay = "code"
)

// currencyData is what the server knows of a currency.
type currencyData struct {
	symbol string
	narrow string
	digits int
}

// currencies are the symbols English uses and each currency's fraction
// digits.
var currencies = map[Currency]currencyData{
	UnitedStatesDollar: {symbol: "$", narrow: "$", digits: 2},
	Euro:               {symbol: "€", narrow: "€", digits: 2},
	PoundSterling:      {symbol: "£", narrow: "£", digits: 2},
	JapaneseYen:        {symbol: "¥", narrow: "¥", digits: 0},
	ChineseYuan:        {symbol: "CN¥", narrow: "¥", digits: 2},
	IndianRupee:        {symbol: "₹", narrow: "₹", digits: 2},
	IndonesianRupiah:   {symbol: "IDR", narrow: "Rp", digits: 2},
	SouthKoreanWon:     {symbol: "₩", narrow: "₩", digits: 0},
	BrazilianReal:      {symbol: "R$", narrow: "R$", digits: 2},
	SwissFranc:         {symbol: "CHF", narrow: "CHF", digits: 2},
	CanadianDollar:     {symbol: "CA$", narrow: "$", digits: 2},
	AustralianDollar:   {symbol: "A$", narrow: "$", digits: 2},
}

// localSymbols are the symbols a locale writes differently from English.
var localSymbols = map[Locale]map[Currency]string{
	BritishEnglish:      {UnitedStatesDollar: "US$"},
	French:              {UnitedStatesDollar: "$US", CanadianDollar: "$CA", AustralianDollar: "$AU", PoundSterling: "£GB", ChineseYuan: "CNY"},
	Spanish:             {UnitedStatesDollar: "US$"},
	BrazilianPortuguese: {UnitedStatesDollar: "US$", JapaneseYen: "JP¥"},
	Japanese:            {JapaneseYen: "￥", ChineseYuan: "元"},
	Indonesian:          {UnitedStatesDollar: "US$", IndonesianRupiah: "Rp"},
}

// fractionDigits is how many fraction digits amounts of currency show.
func (currency Currency) fractionDigits() int {
	if data, known := currencies[currency]; known {
		return data.digits
	}
	return 2
}

// label is how locale shows the currency.
func (currency Currency) label(locale Locale, display CurrencyDisplay) string {
	data, known := currencies[currency]
	switch {
	case display == CurrencyDisplayCode || !known:
		return string(currency)
	case display == CurrencyDisplayNarrowSymbol:
		return data.narrow
	}
	if symbol, local := localSymbols[locale][currency]; local {
		return symbol
	}
	return data.symbol
}

// withCurrency writes an amount with its currency label where locale puts
// it. A label ending in a letter is always set apart from the number.
func withCurrency(amount string, label string, locale numberSymbols) string {
	runes := []rune(label)
	spaced := locale.currencySpace || len(runes) > 0 && unicode.IsLetter(runes[len(runes)-1])
	if locale.currencyFirst {
		if spaced {
			return label + noBreakSpace + amount
		}
		return label + amount
	}
	return amount + noBreakSpace + label
}
