package design

import (
	"strings"

	"github.com/raitucarp/gomix/element"
)

// ModeAttribute is the attribute that turns modes on for an element and
// what it holds, as SetMode writes it.
const ModeAttribute = "data-design-mode"

// modeRecord is a mode and what it changes.
type modeRecord struct {
	name  string
	parts parts
}

// Mode adds a mode named name: settings, colour scales, roles and a
// default palette that take effect inside an element that turns the mode
// on with SetMode, such as "compact" or "high-contrast". Light and dark
// are not modes: every role has a value for each.
func Mode(name string, params ...Param) Param {
	record := &modeRecord{name: name, parts: collect(params)}
	return paramFunction(func(parts *parts) {
		parts.modes = append(parts.modes, record)
	})
}

// SetMode turns modes on for el and everything inside it.
func SetMode(el element.IsElement, modes ...string) *element.HtmlElement {
	moded := el.Element()
	moded.AddAttribute(ModeAttribute, strings.Join(modes, " "))
	return moded
}

// modeSelector selects the elements, inside scope, that turn the mode on.
func modeSelector(scope string, mode string) []string {
	attribute := "[" + ModeAttribute + `~="` + mode + `"]`
	return []string{scope + attribute, scope + " " + attribute}
}
