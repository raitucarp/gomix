package password_input

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// hiddenUntilScripted keeps a part that needs the behaviour script hidden
// while it carries the hidden attribute, which the script removes.
var hiddenUntilScripted = styles.Is(styles.SelectorParam("[hidden]"), styles.Hidden())

// recipe is the password input's default look.
var recipe = ui.NewRecipe("password-input",
	ui.RecipeBase(
		ui.RootStyle(styles.Grid(), styles.Gap(2), styles.WFull()),
		ui.PartStyle(partControl, styles.Relative(), styles.WFull()),
		ui.PartStyle(partInput,
			styles.WFull(), styles.MinW(0), styles.AppearanceNone(), styles.RoundedMd(), styles.BgTransparent(),
			styles.TextColor(ui.TokenInk), styles.OutlineNone(), styles.TransitionColors(),
			styles.Placeholder(styles.TextColor(ui.TokenInkFaint)),
			styles.Disabled(styles.Opacity(value.Number(0.5)), styles.CursorNotAllowed()),
			ui.StateInvalid(styles.BorderColor(ui.TokenEdgeError)),
		),
		ui.PartStyle(partToggle,
			styles.Absolute(), styles.InsetY(0), styles.End(0), styles.Flex(), styles.ItemsCenter(), styles.JustifyCenter(),
			styles.BgTransparent(), styles.Border(value.Number(0)), styles.RoundedMd(), styles.CursorPointer(),
			styles.TextColor(ui.TokenInkSoft), styles.Hover(styles.TextColor(ui.TokenInk)),
			styles.FocusVisible(styles.OutlineNone(), focusRing, focusRingColor),
			styles.Disabled(styles.CursorNotAllowed(), styles.Opacity(value.Number(0.5))),
			hiddenUntilScripted,
		),
		ui.PartStyle(partIndicator, styles.FlexNone()),
		ui.PartStyle(partStrength, styles.Flex(), styles.ItemsCenter(), styles.Gap(3), hiddenUntilScripted),
		ui.PartStyle(partMeter, styles.Grow(), styles.MinW(0), styles.H(2)),
		ui.PartStyle(partStrengthText, styles.TextXs(), styles.TextColor(ui.TokenInkSoft), styles.WhitespaceNowrap(), styles.MinW(16)),
	),

	ui.RecipeVariant(ui.KeySize, string(SizeXs),
		ui.PartStyle(partInput, styles.H(8), styles.Px(2), styles.Pe(8), styles.TextXs()),
		ui.PartStyle(partToggle, styles.W(8), styles.TextXs()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeSm),
		ui.PartStyle(partInput, styles.H(9), styles.Px(3), styles.Pe(9), styles.TextSm()),
		ui.PartStyle(partToggle, styles.W(9), styles.TextSm()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeMd),
		ui.PartStyle(partInput, styles.H(10), styles.Px(3), styles.Pe(10), styles.TextSm()),
		ui.PartStyle(partToggle, styles.W(10), styles.TextBase()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeLg),
		ui.PartStyle(partInput, styles.H(11), styles.Px(4), styles.Pe(11), styles.TextBase()),
		ui.PartStyle(partToggle, styles.W(11), styles.TextLg()),
	),

	ui.RecipeVariant(ui.KeyVariant, string(Outline),
		ui.PartStyle(partInput,
			styles.Border(), styles.BorderColor(ui.TokenEdge), styles.BgColor(ui.TokenSurface),
			styles.Focus(styles.BorderColor(ui.TokenPaletteHalo), focusRing, focusRingColor),
			ui.StateInvalid(styles.Focus(styles.BorderColor(ui.TokenEdgeError), focusRing, errorRingColor)),
		),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Subtle),
		ui.PartStyle(partInput,
			styles.Border(), styles.BorderTransparent(), styles.BgColor(ui.TokenSurfaceTint),
			styles.Focus(styles.BorderColor(ui.TokenPaletteHalo), focusRing, focusRingColor),
			ui.StateInvalid(styles.Focus(styles.BorderColor(ui.TokenEdgeError), focusRing, errorRingColor)),
		),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Flushed),
		ui.PartStyle(partInput,
			styles.BorderB(), styles.BorderColor(ui.TokenEdge), styles.RoundedNone(), styles.Ps(0),
			styles.Focus(styles.BorderColor(ui.TokenPaletteHalo)),
		),
	),

	ui.RecipeDefault(ui.KeyVariant, string(Outline)),
	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
)
