package indicator

import (
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// edge is where an indicator sits along one axis, and how far it moves, in
// percent of its own size, to centre itself there.
type edge struct {
	inset styles.ApplyProp
	shift float64
}

// The vertical edges.
var (
	top    = edge{inset: styles.Top(0), shift: -50}
	middle = edge{inset: styles.TopFraction(0.5), shift: -50}
	bottom = edge{inset: styles.Bottom(0), shift: 50}
)

// The horizontal edges, in the text direction.
var (
	start  = edge{inset: styles.Start(0), shift: -50}
	center = edge{inset: styles.StartFraction(0.5), shift: -50}
	end    = edge{inset: styles.End(0), shift: 50}
)

// placed pins an indicator at a vertical and a horizontal edge, centred on
// both, mirroring the horizontal shift in right-to-left text.
func placed(vertical edge, horizontal edge) []styles.ApplyProp {
	return []styles.ApplyProp{
		vertical.inset,
		horizontal.inset,
		styles.TranslateXY(value.Percent(horizontal.shift), value.Percent(vertical.shift)),
		styles.In(styles.SelectorParam("[dir=rtl]"), styles.TranslateXY(value.Percent(-horizontal.shift), value.Percent(vertical.shift))),
	}
}
