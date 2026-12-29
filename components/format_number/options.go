package formatnumber

// options are the formatting options of a number, named and valued as
// the options of Intl.NumberFormat, so the browser can format the number
// again with them (see Refresh).
type options struct {
	Style                 string          `json:"style,omitempty"`
	Currency              Currency        `json:"currency,omitempty"`
	CurrencyDisplay       CurrencyDisplay `json:"currencyDisplay,omitempty"`
	Unit                  Unit            `json:"unit,omitempty"`
	UnitDisplay           UnitDisplay     `json:"unitDisplay,omitempty"`
	Notation              Notation        `json:"notation,omitempty"`
	CompactDisplay        CompactDisplay  `json:"compactDisplay,omitempty"`
	SignDisplay           SignDisplay     `json:"signDisplay,omitempty"`
	MinimumFractionDigits *int            `json:"minimumFractionDigits,omitempty"`
	MaximumFractionDigits *int            `json:"maximumFractionDigits,omitempty"`
	UseGrouping           *bool           `json:"useGrouping,omitempty"`
}

// The styles of Intl.NumberFormat.
const (
	styleDecimal  = "decimal"
	stylePercent  = "percent"
	styleCurrency = "currency"
	styleUnit     = "unit"
)

// style returns the number's style, decimal unless another was chosen.
func (chosen options) style() string {
	if chosen.Style == "" {
		return styleDecimal
	}
	return chosen.Style
}

// fractionDigits returns the least and most fraction digits the number
// shows: those chosen, else the style's defaults, kept consistent when
// only one of them is chosen.
func (chosen options) fractionDigits() (minimum int, maximum int) {
	switch chosen.style() {
	case stylePercent:
		minimum, maximum = 0, 0
	case styleCurrency:
		minimum = chosen.Currency.fractionDigits()
		maximum = minimum
	default:
		minimum, maximum = 0, 3
	}
	if chosen.MinimumFractionDigits != nil {
		minimum = *chosen.MinimumFractionDigits
		maximum = max(maximum, minimum)
	}
	if chosen.MaximumFractionDigits != nil {
		maximum = *chosen.MaximumFractionDigits
		minimum = min(minimum, maximum)
	}
	return minimum, maximum
}
