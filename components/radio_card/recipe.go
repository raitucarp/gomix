package radio_card

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// checkedItem selects a radio card whose radio is selected.
var checkedItem = styles.SelectorParam(".gomix-radio-card__item:has(> :checked)")

// recipe is the radio card group's default look. Apps can extend it. The
// base styles are the outline variant, so a card drawn outside a group
// still looks right.
var recipe = ui.NewRecipe("radio-card",
	ui.RecipeBase(
		ui.RootStyle(
			styles.Flex(), styles.FlexWrap(), styles.Gap(3), styles.ItemsStretch(),
			styles.Data(styles.SelectorParam("orientation=vertical"), styles.FlexCol()),
		),
		ui.PartStyle(partItem,
			styles.Relative(), styles.Flex(), styles.FlexCol(), styles.Grow(), styles.MinW(0), styles.RoundedLg(), styles.CursorPointer(), styles.SelectNone(),
			styles.Border(), styles.BorderColor(ui.TokenEdge), styles.TextColor(ui.TokenInk), styles.TransitionColors(),
			styles.Has(styles.SelectorParam("> :checked"), styles.BorderColor(ui.TokenPaletteFill), styles.OutlineSolid(), ui.OutlineWidth(1), styles.OutlineColor(ui.TokenPaletteFill)),
			styles.Has(styles.SelectorParam("> :focus-visible"), styles.OutlineSolid(), ui.OutlineWidth(2), styles.OutlineOffset(), styles.OutlineColor(ui.TokenPaletteHalo)),
			styles.Has(styles.SelectorParam("> :disabled"), styles.Opacity(value.Number(0.5)), styles.CursorNotAllowed()),
		),
		ui.PartStyle(partInput, styles.SrOnly()),
		ui.PartStyle(partControl, styles.Flex(), styles.ItemsStart(), styles.Gap(3), styles.Grow()),
		ui.PartStyle(partContent, styles.Flex(), styles.FlexCol(), styles.Gap(1), styles.Grow(), styles.MinW(0)),
		ui.PartStyle(partLabel, styles.FontMedium()),
		ui.PartStyle(partDescription, styles.TextColor(ui.TokenInkSoft)),
		ui.PartStyle(partIndicator,
			styles.InlineFlex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.FlexNone(), styles.W(5), styles.H(5),
			styles.Border(), styles.Rounded(value.Px(9999)), styles.BorderColor(ui.TokenEdgeStrong), styles.TransitionColors(),
			styles.Is(styles.SelectorParam("[hidden]"), styles.Hidden()),
			styles.In(checkedItem, styles.BgColor(ui.TokenPaletteFill), styles.BorderColor(ui.TokenPaletteFill), styles.TextColor(ui.TokenPaletteOnFill)),
		),
		ui.PartStyle(partDot,
			styles.Hidden(), styles.WFraction(0.4), styles.HFraction(0.4), styles.FillCurrent(),
			styles.In(checkedItem, styles.Block()),
		),
		ui.PartStyle(partAddon, styles.BorderT(), styles.BorderColor(ui.TokenEdge), styles.TextColor(ui.TokenInkSoft)),
	),

	ui.RecipeVariant(ui.KeyVariant, string(Outline)),
	ui.RecipeVariant(ui.KeyVariant, string(Surface),
		ui.PartStyle(partItem, styles.Has(styles.SelectorParam("> :checked"), styles.OutlineNone(), styles.BgColor(ui.TokenPaletteSurfaceSoft), styles.BorderColor(ui.TokenPaletteEdge))),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Subtle),
		ui.PartStyle(partItem, styles.BgColor(ui.TokenSurfaceTint), styles.BorderColor(ui.TokenSurfaceTint),
			styles.Has(styles.SelectorParam("> :checked"), styles.OutlineNone(), styles.BgColor(ui.TokenPaletteSurfaceTint), styles.BorderColor(ui.TokenPaletteSurfaceTint)),
		),
		ui.PartStyle(partIndicator, styles.In(checkedItem, styles.BgTransparent(), styles.BorderColor(ui.TokenPaletteInk), styles.TextColor(ui.TokenPaletteInk))),
		ui.PartStyle(partAddon, styles.BorderColor(ui.TokenEdgeFaint)),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Solid),
		ui.PartStyle(partItem, styles.Has(styles.SelectorParam("> :checked"), styles.OutlineNone(), styles.BgColor(ui.TokenPaletteFill), styles.BorderColor(ui.TokenPaletteFill), styles.TextColor(ui.TokenPaletteOnFill))),
		ui.PartStyle(partDescription, styles.In(checkedItem, styles.TextColor(ui.TokenPaletteOnFill), styles.Opacity(value.Number(0.8)))),
		ui.PartStyle(partAddon, styles.In(checkedItem, styles.TextColor(ui.TokenPaletteOnFill), styles.BorderColor(ui.TokenPaletteFillHover))),
		ui.PartStyle(partIndicator, styles.In(checkedItem, styles.BgTransparent(), styles.BorderColor(ui.TokenPaletteOnFill), styles.TextColor(ui.TokenPaletteOnFill))),
	),

	ui.RecipeVariant(ui.KeySize, string(SizeSm),
		ui.PartStyle(partControl, styles.P(3), styles.TextSm()),
		ui.PartStyle(partAddon, styles.Px(3), styles.Py(2), styles.TextXs()),
		ui.PartStyle(partIndicator, styles.W(4), styles.H(4)),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeMd),
		ui.PartStyle(partControl, styles.P(4), styles.TextSm()),
		ui.PartStyle(partAddon, styles.Px(4), styles.Py(2), styles.TextSm()),
		ui.PartStyle(partIndicator, styles.W(5), styles.H(5)),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeLg),
		ui.PartStyle(partControl, styles.P(5), styles.TextBase()),
		ui.PartStyle(partAddon, styles.Px(5), styles.Py(3), styles.TextSm()),
		ui.PartStyle(partIndicator, styles.W(6), styles.H(6)),
	),

	// Invalid, after the variants so it wins over their border colour.
	ui.RecipeCompound(map[ui.VariantKey]string{},
		ui.PartStyle(partItem, styles.In(styles.SelectorParam(".gomix-radio-card[aria-invalid=true]"), styles.BorderColor(ui.TokenEdgeError))),
	),

	ui.RecipeDefault(ui.KeyVariant, string(Outline)),
	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
)
