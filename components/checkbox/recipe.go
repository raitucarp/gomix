package checkbox

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the checkbox's default look. Apps can extend it.
var recipe = ui.NewRecipe("checkbox",
	ui.RecipeBase(
		ui.RootStyle(
			styles.Relative(), styles.InlineFlex(), styles.ItemsCenter(), styles.Gap(2), styles.CursorPointer(), styles.SelectNone(), styles.AlignMiddle(),
			styles.Has(styles.SelectorParam(":disabled"), styles.Opacity(value.Number(0.5)), styles.CursorNotAllowed()),
		),
		ui.PartStyle(partControl,
			styles.Relative(), styles.InlineFlex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.FlexNone(),
			styles.Border(), styles.RoundedSm(), styles.TransitionColors(),
			styles.Has(styles.SelectorParam(":focus-visible"), styles.OutlineSolid(), ui.OutlineWidth(2), styles.OutlineOffset(), styles.OutlineColor(ui.TokenPaletteHalo)),
		),
		ui.PartStyle(partInput,
			styles.Absolute(), styles.Inset(0), styles.Z(1), styles.M(0), styles.WFull(), styles.HFull(), styles.AppearanceNone(), styles.Opacity(value.Number(0)), styles.CursorPointer(),
			styles.Disabled(styles.CursorNotAllowed()),
		),
		ui.PartStyle(partIndicator,
			styles.Hidden(), styles.WFraction(0.8), styles.HFraction(0.8), styles.PointerEventsNone(),
			styles.In(styles.SelectorParam(".gomix-checkbox__control:has(> :checked)"), styles.Block()),
			styles.In(styles.SelectorParam(".gomix-checkbox__control:has(> :indeterminate, > [data-indeterminate])"), styles.Hidden()),
		),
		ui.PartStyle(partIndeterminate,
			styles.Hidden(), styles.WFraction(0.8), styles.HFraction(0.8), styles.PointerEventsNone(),
			styles.In(styles.SelectorParam(".gomix-checkbox__control:has(> :indeterminate, > [data-indeterminate])"), styles.Block()),
		),
		ui.PartStyle(partLabel, styles.TextColor(ui.TokenInk)),
		ui.PartStyle(partGroup,
			styles.Flex(), styles.FlexCol(), styles.Gap(3),
			styles.Data(styles.SelectorParam("orientation=horizontal"), styles.FlexRow(), styles.FlexWrap(), styles.GapX(6)),
		),
	),

	ui.RecipeVariant(ui.KeyVariant, string(Solid),
		ui.PartStyle(partControl,
			styles.BorderColor(ui.TokenEdgeStrong),
			styles.Has(styles.SelectorParam(":checked, :indeterminate, [data-indeterminate]"),
				styles.BgColor(ui.TokenPaletteFill), styles.BorderColor(ui.TokenPaletteFill), styles.TextColor(ui.TokenPaletteOnFill)),
		),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Outline),
		ui.PartStyle(partControl,
			styles.BorderColor(ui.TokenEdge),
			styles.Has(styles.SelectorParam(":checked, :indeterminate, [data-indeterminate]"),
				styles.BorderColor(ui.TokenPaletteFill), styles.TextColor(ui.TokenPaletteInk)),
		),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Subtle),
		ui.PartStyle(partControl,
			styles.BgColor(ui.TokenPaletteSurfaceTint), styles.BorderColor(ui.TokenPaletteSurfaceTint),
			styles.Has(styles.SelectorParam(":checked, :indeterminate, [data-indeterminate]"), styles.TextColor(ui.TokenPaletteInk)),
		),
	),

	ui.RecipeVariant(ui.KeySize, string(SizeXs),
		ui.RootStyle(styles.Gap(1), styles.TextXs()),
		ui.PartStyle(partControl, styles.W(3), styles.H(3)),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeSm),
		ui.RootStyle(styles.Gap(2), styles.TextSm()),
		ui.PartStyle(partControl, styles.W(4), styles.H(4)),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeMd),
		ui.RootStyle(styles.Gap(2), styles.TextSm()),
		ui.PartStyle(partControl, styles.W(5), styles.H(5)),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeLg),
		ui.RootStyle(styles.Gap(3), styles.TextBase()),
		ui.PartStyle(partControl, styles.W(6), styles.H(6)),
	),

	// Invalid, after the variants so it wins over their border colour.
	ui.RecipeCompound(map[ui.VariantKey]string{},
		ui.PartStyle(partControl, styles.Has(styles.SelectorParam("[aria-invalid=true]"), styles.BorderColor(ui.TokenEdgeError))),
	),

	ui.RecipeDefault(ui.KeyVariant, string(Solid)),
	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
)
