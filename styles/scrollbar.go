package styles

import (
	"fmt"

	"github.com/raitucarp/gomix/value"
)

// Scrollbar properties: how wide a scroller's scrollbar is, whether space
// is kept for it, and its colours.
const (
	scrollbarWidthProp  Prop = "scrollbar-width"
	scrollbarGutterProp Prop = "scrollbar-gutter"
	scrollbarColorProp  Prop = "scrollbar-color"
)

// ScrollbarAuto draws the platform's default scrollbar.
func ScrollbarAuto() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(scrollbarWidthProp): "auto"}
	}
}

// ScrollbarThin draws a thin scrollbar.
func ScrollbarThin() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(scrollbarWidthProp): "thin"}
	}
}

// ScrollbarNone hides the scrollbar; the element still scrolls.
func ScrollbarNone() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(scrollbarWidthProp): "none"}
	}
}

// ScrollbarGutterAuto keeps space for the scrollbar only while it shows.
func ScrollbarGutterAuto() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(scrollbarGutterProp): "auto"}
	}
}

// ScrollbarGutterStable always keeps space for the scrollbar, so content
// does not shift when it appears.
func ScrollbarGutterStable() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(scrollbarGutterProp): "stable"}
	}
}

// ScrollbarGutterStableBothEdges keeps the same space on both sides, so
// content stays centred.
func ScrollbarGutterStableBothEdges() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(scrollbarGutterProp): "stable both-edges"}
	}
}

// ScrollbarColor colours the scrollbar's thumb and track.
func ScrollbarColor(thumb value.Value, track value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(scrollbarColorProp): fmt.Sprintf("%s %s", thumb.Value(), track.Value())}
	}
}

// ScrollbarThumbColor colours the scrollbar's thumb over a transparent
// track.
func ScrollbarThumbColor(thumb value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(scrollbarColorProp): thumb.Value() + " transparent"}
	}
}

// ScrollbarColorTransparent makes the scrollbar invisible while keeping its
// space, e.g. until the pointer is over the scroller.
func ScrollbarColorTransparent() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(scrollbarColorProp): "transparent transparent"}
	}
}
