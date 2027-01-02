package struct_form

// Control is how a field is entered: an input type, a textarea, a select
// or a checkbox. The input tag names one; without it the field's Go type
// chooses.
type Control string

// The controls a field can be entered with.
const (
	ControlText          Control = "text"
	ControlEmail         Control = "email"
	ControlPassword      Control = "password"
	ControlTelephone     Control = "tel"
	ControlUrl           Control = "url"
	ControlSearch        Control = "search"
	ControlNumber        Control = "number"
	ControlDate          Control = "date"
	ControlTime          Control = "time"
	ControlDateTimeLocal Control = "datetime-local"
	ControlMonth         Control = "month"
	ControlWeek          Control = "week"
	ControlTextarea      Control = "textarea"
	ControlSelect        Control = "select"
	ControlCheckbox      Control = "checkbox"
)

// controls are the controls the input tag can name.
var controls = []Control{
	ControlText, ControlEmail, ControlPassword, ControlTelephone, ControlUrl, ControlSearch,
	ControlNumber, ControlDate, ControlTime, ControlDateTimeLocal, ControlMonth, ControlWeek,
	ControlTextarea, ControlSelect, ControlCheckbox,
}
