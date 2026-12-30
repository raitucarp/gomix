package styles

import "strings"

// AnchorName makes the element an anchor that other elements can be
// positioned against, under name (a dashed ident such as "--menu-trigger").
func AnchorName(name string) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(anchorNameProp): name}
	}
}

// PositionAnchor positions the element against the anchor called name.
func PositionAnchor(name string) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(positionAnchorProp): name}
	}
}

// PositionArea places the element in an area around its anchor, such as
// "bottom span-right".
func PositionArea(area string) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(positionAreaProp): area}
	}
}

// PositionTryFallbacks lists the positions to try, in order, when the
// element would overflow, such as "flip-block" and "flip-inline".
func PositionTryFallbacks(fallbacks ...string) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(positionTryFallbacksProp): strings.Join(fallbacks, ", ")}
	}
}
