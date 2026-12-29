package formatnumber

// The spaces CLDR puts in formatted numbers.
const (
	noBreakSpace       = "\u00a0"
	narrowNoBreakSpace = "\u202f"
)

// numberSymbols are how a locale writes numbers.
type numberSymbols struct {
	decimal string
	group   string
	// minimumGrouping is how many digits must precede the first group
	// separator: 2 leaves four-digit numbers ungrouped, as Spanish does.
	minimumGrouping int
	// percent writes a percentage; {0} is the number.
	percent string
	// currencyFirst puts the currency before the number;
	// currencySpace separates them with a no-break space.
	currencyFirst bool
	currencySpace bool
	// degreeSpace separates a degree sign from its number.
	degreeSpace bool
	exponent    string
}

// symbols are the number symbols of each known locale.
var symbols = map[Locale]numberSymbols{
	English:             {decimal: ".", group: ",", minimumGrouping: 1, percent: "{0}%", currencyFirst: true, exponent: "E"},
	BritishEnglish:      {decimal: ".", group: ",", minimumGrouping: 1, percent: "{0}%", currencyFirst: true, exponent: "E"},
	German:              {decimal: ",", group: ".", minimumGrouping: 1, percent: "{0}" + noBreakSpace + "%", currencySpace: true, degreeSpace: true, exponent: "E"},
	French:              {decimal: ",", group: narrowNoBreakSpace, minimumGrouping: 1, percent: "{0}" + narrowNoBreakSpace + "%", currencySpace: true, degreeSpace: true, exponent: "E"},
	Spanish:             {decimal: ",", group: ".", minimumGrouping: 2, percent: "{0}" + noBreakSpace + "%", currencySpace: true, degreeSpace: true, exponent: "E"},
	BrazilianPortuguese: {decimal: ",", group: ".", minimumGrouping: 1, percent: "{0}%", currencyFirst: true, currencySpace: true, degreeSpace: true, exponent: "E"},
	Japanese:            {decimal: ".", group: ",", minimumGrouping: 1, percent: "{0}%", currencyFirst: true, exponent: "E"},
	Indonesian:          {decimal: ",", group: ".", minimumGrouping: 1, percent: "{0}%", currencyFirst: true, currencySpace: true, exponent: "E"},
}
