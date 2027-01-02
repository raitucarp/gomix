package styles

import (
	"fmt"
	"strings"

	"github.com/raitucarp/gomix/value"
)

// Opacity fades the colour a colour utility sets to percent of its
// opacity, as Tailwind CSS writes bg-sky-500/50: BgSky(500).Opacity(50)
// writes background-color: color-mix(in oklab, var(--color-sky-500) 50%,
// transparent). It fades the colour of every colour utility, a step of a
// colour scale, a keyword such as TextBlack or a colour given as a value:
// the text, background, border, divide, outline, accent, caret, fill and
// stroke colours, the colours of the shadow, the inset shadow, the ring,
// the inset ring, the ring offset, the text shadow and the drop shadow, and
// the colour stops of the gradients and the masks. A utility that sets no
// colour is left as it is, and so is a keyword no colour can be mixed from,
// such as inherit.
func (apply ApplyProp) Opacity(percent int) ApplyProp {
	return apply.OpacityBy(value.Percent(float64(percent)))
}

// OpacityBy fades the colour a colour utility sets by any amount: a
// percentage, as in OpacityBy(value.Percent(37.5)), or a custom property
// holding one, as in OpacityBy(value.Property("card-alpha")).
func (apply ApplyProp) OpacityBy(amount value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return fadeColors(apply(s), amount.Value())
	}
}

// fadeColors fades each colour a style sets by amount, in a copy: the
// properties of a utility, or those of a variant and its nested variants.
func fadeColors(style StyleProp, amount string) StyleProp {
	switch applied := style.(type) {
	case *Properties:
		faded := make(Properties, len(*applied))
		for property, propertyValue := range *applied {
			faded[property] = fadeColor(property, propertyValue, amount)
		}
		return &faded
	case *variantOf:
		return fadeVariantColors(applied, amount)
	}
	return style
}

// fadeVariantColors fades each colour a variant and its nested variants
// set by amount, in a copy.
func fadeVariantColors(variant *variantOf, amount string) *variantOf {
	faded := &variantOf{variant: variant.variant, params: variant.params, props: make(Props, len(variant.props))}
	for property, propertyValue := range variant.props {
		faded.props[property] = fadeColor(string(property), propertyValue, amount)
	}
	for _, child := range variant.children {
		faded.children = append(faded.children, fadeVariantColors(child, amount))
	}
	return faded
}

// fadeColor mixes a colour with transparent by amount, as Tailwind CSS v4
// does, when property holds a colour that can be mixed.
func fadeColor(property string, color string, amount string) string {
	if !holdsColor(property) || !mixable(color) {
		return color
	}
	return fmt.Sprintf("color-mix(in oklab, %s %s, transparent)", color, amount)
}

// holdsColor reports whether a property, scoped or not, holds one colour:
// a property named for its colour, such as background-color, --ring-color
// or --mask-linear-from-color, the text colour, the fill and stroke, the
// gradient stops and the scrollbar parts. scrollbar-color holds a pair.
func holdsColor(property string) bool {
	if index := strings.LastIndex(property, scopeSeparator); index >= 0 {
		property = property[index+len(scopeSeparator):]
	}
	switch Prop(property) {
	case colorProp, fillProp, strokeProp, gradientFrom, gradientVia, gradientTo, scrollbarThumbProp, scrollbarTrackProp:
		return true
	case scrollbarColorProp:
		return false
	}
	return strings.HasSuffix(property, "-color")
}

// mixable reports whether a colour can be mixed: not a keyword that stands
// for no colour, such as none or auto, nor one that takes a value from
// elsewhere, such as inherit.
func mixable(color string) bool {
	switch strings.ToLower(strings.TrimSpace(color)) {
	case "", "inherit", "initial", "unset", "revert", "revert-layer", "none", "auto":
		return false
	}
	return true
}
