package element

import (
	"slices"
	"strconv"
	"strings"

	"github.com/raitucarp/gomix/value"
)

// MediaQuery is a condition on the reader's device or settings, such as a
// wide screen or a dark colour scheme: the value of a media attribute, and
// the condition of an entry in Sizes. Start one with Media() and chain the
// conditions that must all hold:
//
//	Media().Screen().MinimumWidth(value.Rem(48)).PrefersDark()
//
// Or adds a query that may hold instead, and Not turns the query around.
// A query is a value: chaining makes a new one and leaves the old as it
// was.
type MediaQuery struct {
	device       mediaDevice
	conditions   []string
	negated      bool
	alternatives []MediaQuery
}

// mediaDevice is the kind of device a query is for. The empty kind is
// every device.
type mediaDevice string

const (
	mediaDeviceScreen mediaDevice = "screen"
	mediaDevicePrint  mediaDevice = "print"
)

// Media starts a media query that holds on every device, until conditions
// are chained to it.
func Media() MediaQuery { return MediaQuery{} }

// Screen limits the query to screens.
func (query MediaQuery) Screen() MediaQuery {
	query.device = mediaDeviceScreen
	return query
}

// Print limits the query to printing, and to a print preview.
func (query MediaQuery) Print() MediaQuery {
	query.device = mediaDevicePrint
	return query
}

// MinimumWidth holds when the viewport is at least width wide.
func (query MediaQuery) MinimumWidth(width value.Value) MediaQuery {
	return query.with("(width >= " + width.Value() + ")")
}

// MaximumWidth holds when the viewport is at most width wide.
func (query MediaQuery) MaximumWidth(width value.Value) MediaQuery {
	return query.with("(width <= " + width.Value() + ")")
}

// MinimumHeight holds when the viewport is at least height high.
func (query MediaQuery) MinimumHeight(height value.Value) MediaQuery {
	return query.with("(height >= " + height.Value() + ")")
}

// MaximumHeight holds when the viewport is at most height high.
func (query MediaQuery) MaximumHeight(height value.Value) MediaQuery {
	return query.with("(height <= " + height.Value() + ")")
}

// MinimumResolution holds when the screen has at least dotsPerPixel
// device pixels for each CSS pixel: 2 for most high-density screens.
func (query MediaQuery) MinimumResolution(dotsPerPixel float64) MediaQuery {
	return query.with("(resolution >= " + strconv.FormatFloat(dotsPerPixel, 'f', -1, 64) + "dppx)")
}

// Portrait holds when the viewport is at least as high as it is wide.
func (query MediaQuery) Portrait() MediaQuery {
	return query.with("(orientation: portrait)")
}

// Landscape holds when the viewport is wider than it is high.
func (query MediaQuery) Landscape() MediaQuery {
	return query.with("(orientation: landscape)")
}

// PrefersDark holds when the reader has asked for a dark colour scheme.
func (query MediaQuery) PrefersDark() MediaQuery {
	return query.with("(prefers-color-scheme: dark)")
}

// PrefersLight holds when the reader has asked for a light colour scheme,
// or for none.
func (query MediaQuery) PrefersLight() MediaQuery {
	return query.with("(prefers-color-scheme: light)")
}

// PrefersReducedMotion holds when the reader has asked for less movement
// on the screen.
func (query MediaQuery) PrefersReducedMotion() MediaQuery {
	return query.with("(prefers-reduced-motion: reduce)")
}

// NoMotionPreference holds when the reader has not asked for less
// movement.
func (query MediaQuery) NoMotionPreference() MediaQuery {
	return query.with("(prefers-reduced-motion: no-preference)")
}

// PrefersMoreContrast holds when the reader has asked for more contrast.
func (query MediaQuery) PrefersMoreContrast() MediaQuery {
	return query.with("(prefers-contrast: more)")
}

// PrefersLessContrast holds when the reader has asked for less contrast.
func (query MediaQuery) PrefersLessContrast() MediaQuery {
	return query.with("(prefers-contrast: less)")
}

// ForcedColors holds when the system forces its own small set of colours
// on the page, as a high-contrast mode does.
func (query MediaQuery) ForcedColors() MediaQuery {
	return query.with("(forced-colors: active)")
}

// CanHover holds when the main pointer can rest over an element, as a
// mouse can.
func (query MediaQuery) CanHover() MediaQuery {
	return query.with("(hover: hover)")
}

// CannotHover holds when the main pointer cannot rest over an element, as
// a finger cannot.
func (query MediaQuery) CannotHover() MediaQuery {
	return query.with("(hover: none)")
}

// FinePointer holds when the main pointer is precise, as a mouse is.
func (query MediaQuery) FinePointer() MediaQuery {
	return query.with("(pointer: fine)")
}

// CoarsePointer holds when the main pointer is imprecise, as a finger is.
func (query MediaQuery) CoarsePointer() MediaQuery {
	return query.with("(pointer: coarse)")
}

// Not makes the query hold exactly when it would not.
func (query MediaQuery) Not() MediaQuery {
	query.negated = !query.negated
	return query
}

// Or lists another query: the whole holds when either does.
func (query MediaQuery) Or(alternative MediaQuery) MediaQuery {
	query.alternatives = append(slices.Clip(query.alternatives), alternative)
	return query
}

// String writes the query as a media attribute takes it.
func (query MediaQuery) String() string {
	written := []string{query.single()}
	for _, alternative := range query.alternatives {
		written = append(written, alternative.String())
	}
	return strings.Join(written, ", ")
}

// with adds a condition, leaving the query it was called on as it was.
func (query MediaQuery) with(condition string) MediaQuery {
	query.conditions = append(slices.Clip(query.conditions), condition)
	return query
}

// single writes the query without its alternatives.
func (query MediaQuery) single() string {
	conditions := strings.Join(query.conditions, " and ")
	var written string
	switch {
	case query.device != "" && conditions != "":
		written = string(query.device) + " and " + conditions
	case query.device != "":
		written = string(query.device)
	case conditions != "":
		written = conditions
	default:
		written = "all"
	}
	if !query.negated {
		return written
	}
	if query.device == "" && len(query.conditions) > 1 {
		return "not (" + conditions + ")"
	}
	return "not " + written
}
