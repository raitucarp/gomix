package styles

import (
	"fmt"

	"github.com/raitucarp/gomix/value"
)

// The scrollbar's thumb and track colours are kept apart, in
// --scrollbar-thumb and --scrollbar-track, and each thumb or track utility
// writes the whole scrollbar-color pair from both, as Tailwind CSS does.
// CSS has no colour for one part alone, so a part no utility sets falls
// back: the thumb to the text colour, the track to transparent.
// ScrollbarThumbBlue(700) alone draws a blue thumb on a transparent track;
// ScrollbarTrackGray(100) alone draws a thumb in the text colour on a grey
// track. The two variables are not registered with @property, so a part set
// on an ancestor carries down to its descendants, as scrollbar-color itself
// does.
const (
	scrollbarThumbProp Prop = "--scrollbar-thumb"
	scrollbarTrackProp Prop = "--scrollbar-track"
)

// scrollbarColors is the scrollbar-color pair every thumb and track utility
// writes.
var scrollbarColors = fmt.Sprintf("var(%s, currentColor) var(%s, transparent)", scrollbarThumbProp, scrollbarTrackProp)

// scrollbarPart sets one part of the scrollbar to a colour and writes the
// pair.
func scrollbarPart(part Prop, color func(s *Style) string) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(part):               color(s),
			string(scrollbarColorProp): scrollbarColors,
		}
	}
}

// scrollbarKeyword sets one part of the scrollbar to a colour keyword.
func scrollbarKeyword(part Prop, keyword string) ApplyProp {
	return scrollbarPart(part, func(s *Style) string { return keyword })
}

// scrollbarThemeColor sets one part of the scrollbar to a colour of the
// theme, such as black or blue-500.
func scrollbarThemeColor(part Prop, key string) ApplyProp {
	return scrollbarPart(part, func(s *Style) string { return s.theme.UseVarKey(themeColor, key) })
}

// scrollbarThumbStep colours the thumb with a step of a colour scale.
func scrollbarThumbStep(scale string, step int) ApplyProp {
	return scrollbarThemeColor(scrollbarThumbProp, paletteKey(scale, step))
}

// scrollbarTrackStep colours the track with a step of a colour scale.
func scrollbarTrackStep(scale string, step int) ApplyProp {
	return scrollbarThemeColor(scrollbarTrackProp, paletteKey(scale, step))
}

// ScrollbarThumbColor colours the scrollbar's thumb with any colour; the
// track keeps its own colour, or is transparent.
func ScrollbarThumbColor(thumb value.Value) ApplyProp {
	return scrollbarPart(scrollbarThumbProp, func(s *Style) string { return thumb.Value() })
}

// ScrollbarTrackColor colours the scrollbar's track with any colour; the
// thumb keeps its own colour, or takes the text colour.
func ScrollbarTrackColor(track value.Value) ApplyProp {
	return scrollbarPart(scrollbarTrackProp, func(s *Style) string { return track.Value() })
}

// ScrollbarThumbInherit gives the thumb its parent's thumb colour.
func ScrollbarThumbInherit() ApplyProp { return scrollbarKeyword(scrollbarThumbProp, "inherit") }

// ScrollbarThumbCurrent colours the thumb with the text colour.
func ScrollbarThumbCurrent() ApplyProp { return scrollbarKeyword(scrollbarThumbProp, "currentColor") }

// ScrollbarThumbTransparent hides the thumb.
func ScrollbarThumbTransparent() ApplyProp {
	return scrollbarKeyword(scrollbarThumbProp, "transparent")
}

// ScrollbarThumbBlack colours the thumb black.
func ScrollbarThumbBlack() ApplyProp { return scrollbarThemeColor(scrollbarThumbProp, "black") }

// ScrollbarThumbWhite colours the thumb white.
func ScrollbarThumbWhite() ApplyProp { return scrollbarThemeColor(scrollbarThumbProp, "white") }

// ScrollbarTrackInherit gives the track its parent's track colour.
func ScrollbarTrackInherit() ApplyProp { return scrollbarKeyword(scrollbarTrackProp, "inherit") }

// ScrollbarTrackCurrent colours the track with the text colour.
func ScrollbarTrackCurrent() ApplyProp { return scrollbarKeyword(scrollbarTrackProp, "currentColor") }

// ScrollbarTrackTransparent makes the track transparent.
func ScrollbarTrackTransparent() ApplyProp {
	return scrollbarKeyword(scrollbarTrackProp, "transparent")
}

// ScrollbarTrackBlack colours the track black.
func ScrollbarTrackBlack() ApplyProp { return scrollbarThemeColor(scrollbarTrackProp, "black") }

// ScrollbarTrackWhite colours the track white.
func ScrollbarTrackWhite() ApplyProp { return scrollbarThemeColor(scrollbarTrackProp, "white") }
