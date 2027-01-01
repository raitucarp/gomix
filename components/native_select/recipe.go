package native_select

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the native select's default look. Apps can extend it.
var recipe = ui.NewRecipe("native-select",
	ui.RecipeBase(
		ui.RootStyle(
			styles.Relative(), styles.WFull(), styles.Z(0),
			styles.Has(styles.SelectorParam(":disabled"), styles.Opacity(value.Number(0.5))),
		),
		ui.PartStyle(partField,
			styles.BoxBorder(), styles.WFull(), styles.MinW(0), styles.AppearanceNone(), styles.RoundedMd(), styles.CursorPointer(),
			styles.TextColor(ui.TokenInk), styles.TransitionColors(), styles.Border(), styles.BorderTransparent(), styles.BgTransparent(),
			styles.Disabled(styles.CursorNotAllowed()),
		),
		ui.PartStyle(partIndicator,
			styles.Absolute(), styles.InsetY(0), styles.MyAuto(), styles.Z(1), styles.PointerEventsNone(), styles.TextColor(ui.TokenInkSoft),
		),
		ui.PartStyle(partOption, styles.BgColor(ui.TokenSurfaceCard), styles.TextColor(ui.TokenInk), styles.Disabled(styles.TextColor(ui.TokenInkFaint))),
		ui.PartStyle(partOptionGroup, styles.BgColor(ui.TokenSurfaceCard), styles.TextColor(ui.TokenInkSoft)),
	),

	// Sizes come before variants, so a variant's padding wins.
	ui.RecipeVariant(ui.KeySize, string(SizeXs), ui.PartStyle(partField, styles.H(8), styles.Ps(2), styles.Pe(7), styles.TextXs()), ui.PartStyle(partIndicator, styles.End(2))),
	ui.RecipeVariant(ui.KeySize, string(SizeSm), ui.PartStyle(partField, styles.H(9), styles.Ps(3), styles.Pe(8), styles.TextSm()), ui.PartStyle(partIndicator, styles.End(2))),
	ui.RecipeVariant(ui.KeySize, string(SizeMd), ui.PartStyle(partField, styles.H(10), styles.Ps(3), styles.Pe(8), styles.TextSm()), ui.PartStyle(partIndicator, styles.End(3))),
	ui.RecipeVariant(ui.KeySize, string(SizeLg), ui.PartStyle(partField, styles.H(11), styles.Ps(4), styles.Pe(9), styles.TextBase()), ui.PartStyle(partIndicator, styles.End(3))),
	ui.RecipeVariant(ui.KeySize, string(SizeXl), ui.PartStyle(partField, styles.H(12), styles.Ps(4), styles.Pe(10), styles.TextLg()), ui.PartStyle(partIndicator, styles.End(4))),

	ui.RecipeVariant(ui.KeyVariant, string(Outline),
		ui.PartStyle(partField, styles.BorderColor(ui.TokenEdge)),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Subtle),
		ui.PartStyle(partField, styles.BorderColor(ui.TokenSurfaceTint), styles.BgColor(ui.TokenSurfaceTint)),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Plain)),
	ui.RecipeVariant(ui.KeyVariant, string(Ghost),
		ui.PartStyle(partField, styles.Hover(styles.BgColor(ui.TokenSurfaceTint))),
	),

	// States, after the variants so they win over their border.
	ui.RecipeCompound(map[ui.VariantKey]string{},
		ui.PartStyle(partField,
			styles.FocusVisible(styles.OutlineSolid(), ui.OutlineWidth(1), styles.OutlineColor(ui.TokenPaletteHalo), styles.BorderColor(ui.TokenPaletteHalo)),
			ui.StateInvalid(styles.BorderColor(ui.TokenEdgeError), styles.FocusVisible(styles.OutlineColor(ui.TokenEdgeError))),
			styles.Data(styles.SelectorParam("placeholder"), styles.Has(styles.SelectorParam("option[value='']:checked"), styles.TextColor(ui.TokenInkFaint))),
		),
	),

	ui.RecipeDefault(ui.KeyVariant, string(Outline)),
	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
)
