package state

// Attribute is an attribute a reaction can keep up to date, such as
// whether a button's panel is open.
type Attribute string

// The attributes a reaction can set. ARIA states take true and false as
// text, so a flag sets them as it is.
const (
	AriaBusy      Attribute = "aria-busy"
	AriaChecked   Attribute = "aria-checked"
	AriaCurrent   Attribute = "aria-current"
	AriaDisabled  Attribute = "aria-disabled"
	AriaExpanded  Attribute = "aria-expanded"
	AriaHidden    Attribute = "aria-hidden"
	AriaInvalid   Attribute = "aria-invalid"
	AriaLabel     Attribute = "aria-label"
	AriaPressed   Attribute = "aria-pressed"
	AriaSelected  Attribute = "aria-selected"
	AriaValueNow  Attribute = "aria-valuenow"
	AriaValueText Attribute = "aria-valuetext"
	Title         Attribute = "title"
)
