package slider

// RoundedFull writes calc(infinity+1px), which browsers reject for want of
// spaces around the plus sign, so the slider rounds its parts itself.
var (
	// roundedPill rounds the ends of the track and the range.
	roundedPill = Rounded(ValuePx(9999.0))
	// circle rounds a thumb or a mark into a circle.
	circle = Rounded(Percent(50))
)
