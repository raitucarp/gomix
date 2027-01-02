package styles

import (
	"fmt"

	"github.com/raitucarp/gomix/value"
)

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

// DivideX draws a border between children laid out in a row, 1px wide by
// default, on the end side of each child but the last, or on the start
// side after DivideXReverse, as in Tailwind CSS.
func DivideX(val ...value.Value) ApplyProp {
	width := propWidthValue(val...)
	return func(s *Style) StyleProp {
		return &Properties{
			notLastChildProp(borderInlineStartWidthProp): reversedWidth(width, divideXReverseProp),
			notLastChildProp(borderInlineEndWidthProp):   unreversedWidth(width, divideXReverseProp),
		}
	}
}

// DivideY draws a border between children laid out in a column, 1px wide
// by default, below each child but the last, or above it after
// DivideYReverse, as in Tailwind CSS.
func DivideY(val ...value.Value) ApplyProp {
	width := propWidthValue(val...)
	return func(s *Style) StyleProp {
		return &Properties{
			notLastChildProp(borderTopWidthProp):    reversedWidth(width, divideYReverseProp),
			notLastChildProp(borderBottomWidthProp): unreversedWidth(width, divideYReverseProp),
		}
	}
}

// DivideXReverse moves the borders of DivideX to the start side of each
// child, for children laid out in reverse order.
func DivideXReverse(val ...value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			notLastChildProp(divideXReverseProp): "1",
		}
	}
}

// DivideYReverse moves the borders of DivideY above each child, for
// children laid out in reverse order.
func DivideYReverse(val ...value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			notLastChildProp(divideYReverseProp): "1",
		}
	}
}

// reversedWidth is the width of the border on the side a divider takes
// when its children are reversed: width once reverse is set to 1, none
// while it is unset or 0.
func reversedWidth(width string, reverse Prop) string {
	return fmt.Sprintf("calc(%s * var(%s, 0))", width, reverse)
}

// unreversedWidth is the width of the border on the side a divider takes
// in the usual order: width while reverse is unset or 0, none once it is 1.
func unreversedWidth(width string, reverse Prop) string {
	return fmt.Sprintf("calc(%s * calc(1 - var(%s, 0)))", width, reverse)
}
