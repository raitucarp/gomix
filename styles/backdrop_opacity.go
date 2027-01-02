package styles

import (
	"strconv"

	"github.com/raitucarp/gomix/value"
)

// BackdropOpacity fades what shows through behind the element to percent
// of its opacity: BackdropOpacity(60) is opacity(60%) among the backdrop
// filters.
func BackdropOpacity(percent int) ApplyProp {
	return setBackdropFilter(backdropOpacityFilterProp, "opacity("+strconv.Itoa(percent)+"%)")
}

// BackdropOpacityBy fades what shows through behind the element by any
// amount, as in BackdropOpacityBy(value.Number(0.6)).
func BackdropOpacityBy(val value.Value) ApplyProp {
	return setBackdropFilter(backdropOpacityFilterProp, "opacity("+val.Value()+")")
}
