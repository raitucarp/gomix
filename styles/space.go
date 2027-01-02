package styles

import "github.com/raitucarp/gomix/value"

// Space utilities put space between an element's children with margins on
// every child but the last, as in Tailwind CSS. Each axis keeps a custom
// property that the reverse utilities set, for children laid out in
// reverse order (FlexRowReverse, FlexColReverse).
const (
	spaceXReverseProp Prop = "--space-x-reverse"
	spaceYReverseProp Prop = "--space-y-reverse"
)

// spaceBetween writes the margins that put distance between the children,
// on the side that the axis's reverse property picks.
func spaceBetween(distance string, reverse Prop, start Prop, end Prop) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			notLastChildProp(reverse): "0",
			notLastChildProp(start):   "calc(" + distance + " * var(" + string(reverse) + "))",
			notLastChildProp(end):     "calc(" + distance + " * calc(1 - var(" + string(reverse) + ")))",
		}
	}
}

// SpaceX puts a step of the spacing scale between children laid out in a
// row.
func SpaceX[Step SpacingStep](step Step) ApplyProp {
	return spaceBetween(spacing(step), spaceXReverseProp, marginInlineStartProp, marginInlineEndProp)
}

// NegSpaceX overlaps children laid out in a row by a step of the spacing
// scale.
func NegSpaceX[Step SpacingStep](step Step) ApplyProp {
	return spaceBetween(negativeSpacing(step), spaceXReverseProp, marginInlineStartProp, marginInlineEndProp)
}

// SpaceXPx puts one pixel between children laid out in a row.
func SpaceXPx() ApplyProp {
	return spaceBetween("1px", spaceXReverseProp, marginInlineStartProp, marginInlineEndProp)
}

// NegSpaceXPx overlaps children laid out in a row by one pixel.
func NegSpaceXPx() ApplyProp {
	return spaceBetween("-1px", spaceXReverseProp, marginInlineStartProp, marginInlineEndProp)
}

// SpaceXBy puts any length between children laid out in a row.
func SpaceXBy(val value.Value) ApplyProp {
	return spaceBetween(val.Value(), spaceXReverseProp, marginInlineStartProp, marginInlineEndProp)
}

// SpaceXReverse moves SpaceX's space to the other side of each child, for
// a row laid out in reverse (FlexRowReverse). Give it after SpaceX.
func SpaceXReverse() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{notLastChildProp(spaceXReverseProp): "1"}
	}
}

// SpaceY puts a step of the spacing scale between children stacked in a
// column.
func SpaceY[Step SpacingStep](step Step) ApplyProp {
	return spaceBetween(spacing(step), spaceYReverseProp, marginBlockStartProp, marginBlockEndProp)
}

// NegSpaceY overlaps children stacked in a column by a step of the spacing
// scale.
func NegSpaceY[Step SpacingStep](step Step) ApplyProp {
	return spaceBetween(negativeSpacing(step), spaceYReverseProp, marginBlockStartProp, marginBlockEndProp)
}

// SpaceYPx puts one pixel between children stacked in a column.
func SpaceYPx() ApplyProp {
	return spaceBetween("1px", spaceYReverseProp, marginBlockStartProp, marginBlockEndProp)
}

// NegSpaceYPx overlaps children stacked in a column by one pixel.
func NegSpaceYPx() ApplyProp {
	return spaceBetween("-1px", spaceYReverseProp, marginBlockStartProp, marginBlockEndProp)
}

// SpaceYBy puts any length between children stacked in a column.
func SpaceYBy(val value.Value) ApplyProp {
	return spaceBetween(val.Value(), spaceYReverseProp, marginBlockStartProp, marginBlockEndProp)
}

// SpaceYReverse moves SpaceY's space to the other side of each child, for
// a column laid out in reverse (FlexColReverse). Give it after SpaceY.
func SpaceYReverse() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{notLastChildProp(spaceYReverseProp): "1"}
	}
}
