package styles

import "github.com/raitucarp/gomix/value"

func AutoRowsAuto() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(gridAutoRowsProp): "auto",
		}
	}
}

func AutoRowsMin() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(gridAutoRowsProp): "min-content",
		}
	}
}

func AutoRowsMax() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(gridAutoRowsProp): "max-content",
		}
	}
}

func AutoRowsFr() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(gridAutoRowsProp): "minmax(0, 1fr)",
		}
	}
}

func AutoRowsBy(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(gridAutoRowsProp): val.Value(),
		}
	}
}

// AutoRows sizes the grid's implicit rows to a step of the spacing scale:
// AutoRows(16) is calc(var(--spacing) * 16).
func AutoRows[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(gridAutoRowsProp): spacing(step)}
	}
}
