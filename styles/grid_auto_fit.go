package styles

import (
	"fmt"

	"github.com/raitucarp/gomix/value"
)

// GridColsAutoFit fits as many columns as there is room for, each at least
// minimum wide (or the whole width, when that is narrower), and stretches
// them to fill the row.
func GridColsAutoFit(minimum value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(gridTemplateColumnsProp): fmt.Sprintf("repeat(auto-fit, minmax(min(%s, 100%%), 1fr))", minimum.Value()),
		}
	}
}
