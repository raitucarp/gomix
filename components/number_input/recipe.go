package number_input

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// hiddenUntilScripted keeps a part that needs the behaviour script hidden
// while it carries the hidden attribute, which the script removes.
var hiddenUntilScripted = styles.Is(styles.SelectorParam("[hidden]"), styles.Hidden())

// stepButton is the look both step buttons share.
var stepButton = []styles.ApplyProp{
	styles.Flex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.Grow(), styles.MinH(0), styles.SelectNone(),
	styles.BgTransparent(), styles.Border(value.Number(0)), styles.TextColor(ui.TokenInkSoft), styles.CursorPointer(),
	styles.TransitionColors(),
	styles.Hover(styles.BgColor(ui.TokenSurfaceTint), styles.TextColor(ui.TokenInk)),
	styles.Disabled(styles.Opacity(value.Number(0.5)), styles.CursorNotAllowed(), styles.Hover(styles.BgTransparent())),
	hiddenUntilScripted,
}

// recipe is the number input's default look.
var recipe = ui.NewRecipe("number-input",
	ui.RecipeBase(
		ui.RootStyle(styles.Relative(), styles.Flex(), styles.WFull()),
		ui.PartStyle(partInput,
			styles.Grow(), styles.WFull(), styles.MinW(0), styles.AppearanceNone(), styles.RoundedMd(), styles.BgTransparent(),
			styles.TextColor(ui.TokenInk), styles.OutlineNone(), styles.TransitionColors(), styles.TabularNums(),
			styles.Placeholder(styles.TextColor(ui.TokenInkFaint)),
			styles.Disabled(styles.Opacity(value.Number(0.5)), styles.CursorNotAllowed()),
			ui.StateInvalid(styles.BorderColor(ui.TokenEdgeError)),
		),
		ui.PartStyle(partControl,
			styles.Absolute(), styles.InsetY(0), styles.End(0), styles.Flex(), styles.FlexCol(), styles.W(6), styles.M(0),
			styles.BorderS(), styles.BorderColor(ui.TokenEdge), styles.OverflowHidden(),
			styles.Has(styles.SelectorParam("> [hidden]"), styles.Hidden()),
		),
		ui.PartStyle(partIncrement, stepButton...),
		ui.PartStyle(partDecrement, stepButton...),
	),

	ui.RecipeVariant(ui.KeySize, string(SizeXs), ui.PartStyle(partInput, styles.H(8), styles.Px(2), styles.TextXs()), ui.RootStyle(styles.TextXs())),
	ui.RecipeVariant(ui.KeySize, string(SizeSm), ui.PartStyle(partInput, styles.H(9), styles.Px(3), styles.TextSm()), ui.RootStyle(styles.TextSm())),
	ui.RecipeVariant(ui.KeySize, string(SizeMd), ui.PartStyle(partInput, styles.H(10), styles.Px(3), styles.TextSm()), ui.RootStyle(styles.TextSm())),
	ui.RecipeVariant(ui.KeySize, string(SizeLg), ui.PartStyle(partInput, styles.H(11), styles.Px(4), styles.TextBase()), ui.RootStyle(styles.TextBase())),

	ui.RecipeVariant(ui.KeyVariant, string(Outline),
		ui.PartStyle(partInput,
			styles.Border(), styles.BorderColor(ui.TokenEdge), styles.BgColor(ui.TokenSurface),
			styles.Focus(styles.BorderColor(ui.TokenPaletteHalo), focusRing, focusRingColor),
			ui.StateInvalid(styles.Focus(styles.BorderColor(ui.TokenEdgeError), focusRing, errorRingColor)),
		),
		ui.PartStyle(partControl, styles.My(1), styles.Me(1), styles.RoundedSm()),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Subtle),
		ui.PartStyle(partInput,
			styles.Border(), styles.BorderTransparent(), styles.BgColor(ui.TokenSurfaceTint),
			styles.Focus(styles.BorderColor(ui.TokenPaletteHalo), focusRing, focusRingColor),
			ui.StateInvalid(styles.Focus(styles.BorderColor(ui.TokenEdgeError), focusRing, errorRingColor)),
		),
		ui.PartStyle(partControl, styles.BorderColor(ui.TokenEdgeStrong)),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Flushed),
		ui.PartStyle(partInput,
			styles.BorderB(), styles.BorderColor(ui.TokenEdge), styles.RoundedNone(), styles.Ps(0),
			styles.Focus(styles.BorderColor(ui.TokenPaletteHalo)),
		),
		ui.PartStyle(partControl, styles.BorderS(value.Number(0))),
	),

	ui.RecipeVariant(keyLayout, string(Stacked),
		ui.PartStyle(partInput, styles.Pe(8)),
		ui.PartStyle(partDecrement, styles.BorderT(), styles.BorderColor(ui.TokenEdge)),
	),
	ui.RecipeVariant(keyLayout, string(Stepper),
		ui.RootStyle(styles.ItemsCenter(), styles.Gap(2)),
		ui.PartStyle(partInput, styles.TextCenter()),
		ui.PartStyle(partIncrement, styles.FlexNone(), styles.Border(), styles.BorderColor(ui.TokenEdge), styles.RoundedMd(), styles.BgColor(ui.TokenSurface)),
		ui.PartStyle(partDecrement, styles.FlexNone(), styles.Border(), styles.BorderColor(ui.TokenEdge), styles.RoundedMd(), styles.BgColor(ui.TokenSurface)),
	),
	stepperSize(SizeXs, 8),
	stepperSize(SizeSm, 9),
	stepperSize(SizeMd, 10),
	stepperSize(SizeLg, 11),

	ui.RecipeDefault(ui.KeyVariant, string(Outline)),
	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
	ui.RecipeDefault(keyLayout, string(Stacked)),
)

// stepperSize makes a stepper's buttons squares as tall as the field.
func stepperSize(size Size, side int) ui.RecipeOption {
	return ui.RecipeCompound(map[ui.VariantKey]string{keyLayout: string(Stepper), ui.KeySize: string(size)},
		ui.PartStyle(partIncrement, styles.W(side), styles.H(side)),
		ui.PartStyle(partDecrement, styles.W(side), styles.H(side)),
	)
}
