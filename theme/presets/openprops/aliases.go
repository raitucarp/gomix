package openprops

import (
	"github.com/raitucarp/gomix/theme"
)

// Aliases points gomix's own theme variables at Open Props tokens where the
// two scales mean the same thing, so gomix utilities (FontBold, EaseOut,
// AnimateSpin, …) pick up Open Props values:
//
//   - font weights: thin…black → --font-weight-1…9 (both are 100…900)
//   - easings: ease-in, ease-out, ease-in-out → the middle (-3) of Open
//     Props' five-step curves
//   - animations: spin, ping, pulse, bounce → --animation-spin, …
//
// Font families need no alias: Open Props already uses gomix's names
// (--font-sans, --font-serif, --font-mono).
//
// Scales without a one-to-one match (colors 0–12 vs 25–950, radius, shadow,
// size) are not aliased; use the tokens directly, e.g. openprops.Radius2.
//
// Theme includes the aliases. Params does not, so layering Open Props onto
// another theme keeps that theme's own weights, easings and animations
// unless Aliases is added too.
func Aliases() []theme.ThemeParam {
	alias := func(namespace theme.Namespace, class string, token Token) theme.ThemeParam {
		return theme.Variable(namespace, class, token.Value())
	}

	return []theme.ThemeParam{
		alias(theme.FontWeight, "thin", FontWeight1),
		alias(theme.FontWeight, "extralight", FontWeight2),
		alias(theme.FontWeight, "light", FontWeight3),
		alias(theme.FontWeight, "normal", FontWeight4),
		alias(theme.FontWeight, "medium", FontWeight5),
		alias(theme.FontWeight, "semibold", FontWeight6),
		alias(theme.FontWeight, "bold", FontWeight7),
		alias(theme.FontWeight, "extrabold", FontWeight8),
		alias(theme.FontWeight, "black", FontWeight9),

		alias(theme.Ease, "in", EaseIn3),
		alias(theme.Ease, "out", EaseOut3),
		alias(theme.Ease, "in-out", EaseInOut3),

		alias(theme.Animate, "spin", AnimationSpin),
		alias(theme.Animate, "ping", AnimationPing),
		alias(theme.Animate, "pulse", AnimationPulse),
		alias(theme.Animate, "bounce", AnimationBounce),
	}
}
