package number_input

// format is how the field shows its value while it is not being edited:
// the options of the browser's Intl.NumberFormat.
type format struct {
	Style                 string `json:"style,omitempty"`
	Currency              string `json:"currency,omitempty"`
	Unit                  string `json:"unit,omitempty"`
	MinimumFractionDigits *int   `json:"minimumFractionDigits,omitempty"`
	MaximumFractionDigits *int   `json:"maximumFractionDigits,omitempty"`
}

// The styles of Intl.NumberFormat.
const (
	formatCurrency = "currency"
	formatPercent  = "percent"
	formatUnit     = "unit"
)
