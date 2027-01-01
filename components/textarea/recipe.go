package textarea

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the textarea's default look. Apps can extend it.
var recipe = ui.NewRecipe("textarea",
	ui.RecipeBase(
		ui.RootStyle(
			styles.Block(), styles.BoxBorder(), styles.WFull(), styles.MinW(0), styles.Relative(), styles.AppearanceNone(), styles.RoundedMd(),
			styles.TextColor(ui.TokenInk), styles.TransitionColors(), styles.ResizeY(),
			styles.Placeholder(styles.TextColor(ui.TokenInkFaint)),
			styles.Data(styles.SelectorParam("resize=none"), styles.ResizeNone()),
			styles.Data(styles.SelectorParam("resize=vertical"), styles.ResizeY()),
			styles.Data(styles.SelectorParam("resize=horizontal"), styles.ResizeX()),
			styles.Data(styles.SelectorParam("resize=both"), styles.Resize()),
			// The scripts fit the height wherever field-sizing is not applied.
			styles.Data(styles.SelectorParam("autoresize"), styles.FieldSizingContent(), styles.MinH(16), styles.ResizeNone()),
		),
	),

	// Sizes come before variants, so the flushed variant's zero padding
	// wins over a size's padding.
	ui.RecipeVariant(ui.KeySize, string(SizeXs), ui.RootStyle(styles.Px(2), styles.Py(1), styles.TextXs())),
	ui.RecipeVariant(ui.KeySize, string(SizeSm), ui.RootStyle(styles.Px(3), styles.Py(2), styles.TextSm())),
	ui.RecipeVariant(ui.KeySize, string(SizeMd), ui.RootStyle(styles.Px(3), styles.Py(2), styles.TextSm())),
	ui.RecipeVariant(ui.KeySize, string(SizeLg), ui.RootStyle(styles.Px(4), styles.Py(3), styles.TextBase())),
	ui.RecipeVariant(ui.KeySize, string(SizeXl), ui.RootStyle(styles.Px(4), styles.Py(3), styles.TextLg())),

	ui.RecipeVariant(ui.KeyVariant, string(Outline),
		ui.RootStyle(styles.Border(), styles.BorderColor(ui.TokenEdge), styles.BgTransparent()),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Subtle),
		ui.RootStyle(styles.Border(), styles.BorderColor(ui.TokenSurfaceTint), styles.BgColor(ui.TokenSurfaceTint)),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Flushed),
		ui.RootStyle(
			styles.BorderT(value.Number(0)), styles.BorderX(value.Number(0)), styles.BorderB(), styles.BorderColor(ui.TokenEdge), styles.RoundedNone(), styles.Px(0), styles.BgTransparent(),
			styles.FocusVisible(styles.OutlineNone(), styles.BorderColor(ui.TokenPaletteHalo)),
		),
	),

	// States, applied after every variant so they win over its border.
	ui.RecipeCompound(map[ui.VariantKey]string{},
		ui.RootStyle(
			styles.FocusVisible(styles.OutlineSolid(), ui.OutlineWidth(1), styles.OutlineColor(ui.TokenPaletteHalo), styles.BorderColor(ui.TokenPaletteHalo)),
			ui.StateInvalid(styles.BorderColor(ui.TokenEdgeError), styles.FocusVisible(styles.OutlineColor(ui.TokenEdgeError))),
			ui.StateDisabled(styles.Opacity(value.Number(0.5)), styles.CursorNotAllowed()),
		),
	),

	ui.RecipeDefault(ui.KeyVariant, string(Outline)),
	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
)
