package styles

import (
	"github.com/raitucarp/gomix/value"
)

func Transform(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(transformProp): val.Value(),
		}
	}
}

func TransformNone() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(transformProp): "none",
		}
	}
}

// TransformGpu applies the rotate and skew axes on the GPU.
func TransformGpu() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(transformProp): "translateZ(0) " + transformFunctions,
		}
	}
}

// TransformCpu applies the rotate and skew axes without forcing the GPU.
func TransformCpu() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(transformProp): transformFunctions,
		}
	}
}
