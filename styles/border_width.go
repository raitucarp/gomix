package styles

import "github.com/raitucarp/gomix/value"

// propWidthValue is a border or outline width: 1px by default, or the
// value given. A plain number is taken as pixels, as Tailwind CSS reads
// border-2: Number(2) and Px(2) both give 2px.
func propWidthValue(val ...value.Value) string {
	if len(val) == 0 {
		return "1px"
	}
	return pixelsOf(val[0])
}

func Border(val ...value.Value) ApplyProp {
	return func(s *Style) StyleProp {

		return &Properties{
			string(borderWidthProp): propWidthValue(val...),
		}
	}
}

func BorderX(val ...value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderInlineWidthProp): propWidthValue(val...),
		}
	}
}

func BorderY(val ...value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockWidthProp): propWidthValue(val...),
		}
	}
}

func BorderS(val ...value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderInlineStartWidthProp): propWidthValue(val...),
		}
	}
}

func BorderE(val ...value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderInlineEndWidthProp): propWidthValue(val...),
		}
	}
}

func BorderT(val ...value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderTopWidthProp): propWidthValue(val...),
		}
	}
}

func BorderR(val ...value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderRightWidthProp): propWidthValue(val...),
		}
	}
}

func BorderB(val ...value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBottomWidthProp): propWidthValue(val...),
		}
	}
}

func BorderL(val ...value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderLeftWidthProp): propWidthValue(val...),
		}
	}
}

func DivideX(val ...value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			notLastChildProp(borderInlineStartWidthProp): "0px",
			notLastChildProp(borderInlineEndWidthProp):   propWidthValue(val...),
		}
	}
}

func DivideY(val ...value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			notLastChildProp(borderTopWidthProp):    "0px",
			notLastChildProp(borderBottomWidthProp): propWidthValue(val...),
		}
	}
}

func DivideXReverse(val ...value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(divideXReverseProp): "1",
		}
	}
}

func DivideYReverse(val ...value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(divideYReverseProp): "1",
		}
	}
}
