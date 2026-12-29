package input

// Type is the kind of text an input takes. It picks the keyboard on
// phones, what autofill offers and how the browser validates the value.
type Type string

const (
	TypeText          Type = "text"
	TypeEmail         Type = "email"
	TypePassword      Type = "password"
	TypeSearch        Type = "search"
	TypeTelephone     Type = "tel"
	TypeUrl           Type = "url"
	TypeNumber        Type = "number"
	TypeDate          Type = "date"
	TypeTime          Type = "time"
	TypeDateTimeLocal Type = "datetime-local"
	TypeMonth         Type = "month"
	TypeWeek          Type = "week"
)
