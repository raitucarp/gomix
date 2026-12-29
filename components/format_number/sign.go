package formatnumber

// SignDisplay is when the number shows its sign.
type SignDisplay string

const (
	// SignDisplayAuto shows the sign of negative numbers only.
	SignDisplayAuto SignDisplay = "auto"
	// SignDisplayAlways shows a sign on every number, zero included.
	SignDisplayAlways SignDisplay = "always"
	// SignDisplayExceptZero shows the sign of every number but zero.
	SignDisplayExceptZero SignDisplay = "exceptZero"
	// SignDisplayNegative shows the sign of negative numbers that do not
	// round to zero.
	SignDisplayNegative SignDisplay = "negative"
	// SignDisplayNever shows no sign.
	SignDisplayNever SignDisplay = "never"
)

// sign is the sign written before a number, given whether it is negative
// and whether it rounds to zero.
func (display SignDisplay) sign(negative bool, zero bool) string {
	switch display {
	case SignDisplayAlways:
		if negative {
			return "-"
		}
		return "+"
	case SignDisplayExceptZero:
		switch {
		case zero:
			return ""
		case negative:
			return "-"
		}
		return "+"
	case SignDisplayNegative:
		if negative && !zero {
			return "-"
		}
		return ""
	case SignDisplayNever:
		return ""
	}
	if negative {
		return "-"
	}
	return ""
}
