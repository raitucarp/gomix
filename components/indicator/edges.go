package indicator

// edge is where an indicator sits along one axis, and how far it moves, in
// percent of its own size, to centre itself there.
type edge struct {
	inset ApplyProp
	shift float64
}

// The vertical edges.
var (
	top    = edge{inset: CssTop(0), shift: -50}
	middle = edge{inset: TopFraction(0.5), shift: -50}
	bottom = edge{inset: CssBottom(0), shift: 50}
)

// The horizontal edges, in the text direction.
var (
	start  = edge{inset: Start(0), shift: -50}
	center = edge{inset: StartFraction(0.5), shift: -50}
	end    = edge{inset: End(0), shift: 50}
)

// placed pins an indicator at a vertical and a horizontal edge, centred on
// both, mirroring the horizontal shift in right-to-left text.
func placed(vertical edge, horizontal edge) []ApplyProp {
	return []ApplyProp{
		vertical.inset,
		horizontal.inset,
		TranslateXY(Percent(horizontal.shift), Percent(vertical.shift)),
		In(SelectorParam("[dir=rtl]"), TranslateXY(Percent(-horizontal.shift), Percent(vertical.shift))),
	}
}
