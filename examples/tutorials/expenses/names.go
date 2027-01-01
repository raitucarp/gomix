package expenses

// LedgerAddress is the address of the page: which month it shows, in the
// query string, such as ?month=2027-01. Without one, it shows this month.
type LedgerAddress struct {
	Month string `query:"month"`
}

// LedgerRoute is the one page of the app.
var LedgerRoute = NewRoute[LedgerAddress]("/")

// addressOf is the address of the page showing month.
func addressOf(month Month) string {
	return LedgerRoute.Href(LedgerAddress{Month: month.Code()})
}

// The names of the form's fields.
const (
	descriptionField = "description"
	amountField      = "amount"
	spentField       = "spent"
	categoryField    = "category"
)
