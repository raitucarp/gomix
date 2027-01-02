package styles

import (
	"strconv"

	"github.com/raitucarp/gomix/value"
)

// BackdropOpacity fades what shows through behind the element to percent
// of its opacity: BackdropOpacity(60) is backdrop-filter: opacity(60%).
func BackdropOpacity(percent int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(backdropFilterProp): "opacity(" + strconv.Itoa(percent) + "%)"}
	}
}

// BackdropOpacityBy fades what shows through behind the element by any
// amount, as in BackdropOpacityBy(value.Number(0.6)).
func BackdropOpacityBy(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(backdropFilterProp): "opacity(" + val.Value() + ")"}
	}
}
