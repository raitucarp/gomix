package styles

import (
	"fmt"
)

func SnapNone() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(scrollSnapTypeProp): "none",
		}
	}
}

func SnapX() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(scrollSnapTypeProp): fmt.Sprintf("x var(%s, proximity)", scrollSnapStrictnessProp),
		}
	}
}

func SnapY() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(scrollSnapTypeProp): fmt.Sprintf("y var(%s, proximity)", scrollSnapStrictnessProp),
		}
	}
}

func SnapBoth() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(scrollSnapTypeProp): fmt.Sprintf("both var(%s, proximity)", scrollSnapStrictnessProp),
		}
	}
}

func SnapMandatory() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(scrollSnapStrictnessProp): "mandatory",
		}
	}
}

func SnapProximity() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(scrollSnapStrictnessProp): "proximity",
		}
	}
}
