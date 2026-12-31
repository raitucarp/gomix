package design

import (
	"fmt"

	"github.com/raitucarp/gomix/theme"
	"github.com/raitucarp/gomix/value"
)

// ScaleColor is step key (25 ... 950) of a colour scale, light mode's, as
// a value utilities take: BgColor(ScaleColor("brand", 100)). Name the dark
// steps "brand-dark", and the translucent ones "brand-alpha".
func ScaleColor(scale string, key int) value.Value {
	return value.Literal(theme.Default.UseVarKey(theme.Color, fmt.Sprintf("%s-%d", scale, key)))
}
