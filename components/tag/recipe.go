package tag

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the tag's default look. Apps can extend it.
var recipe = ui.NewRecipe("tag",
	ui.RecipeBase(
		ui.RootStyle(
			styles.InlineFlex(), styles.ItemsCenter(), styles.AlignTop(), styles.MaxWFull(), styles.RoundedMd(),
			styles.FontMedium(), styles.SelectNone(), styles.Border(), styles.BorderTransparent(),
			styles.Is(styles.SelectorParam("[hidden]"), styles.Hidden()),
		),
		ui.PartStyle(partLabel, styles.LineClamp(1)),
		ui.PartStyle(partStartElement, styles.Flex(), styles.ItemsCenter(), styles.FlexNone()),
		ui.PartStyle(partEndElement, styles.Flex(), styles.ItemsCenter(), styles.FlexNone()),
		ui.PartStyle(partCloseTrigger,
			styles.Flex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.RoundedSm(), styles.P(0), styles.BgTransparent(),
			styles.TextColor(value.Literal("currentColor")), styles.Opacity(value.Number(0.7)), styles.CursorPointer(),
			styles.Hover(styles.Opacity(value.Number(1))),
			styles.FocusVisible(styles.Opacity(value.Number(1)), styles.OutlineSolid(), styles.OutlineColor(ui.TokenPaletteHalo)),
			styles.Disabled(styles.CursorNotAllowed(), styles.Opacity(value.Number(0.4))),
		),
	),

	ui.RecipeVariant(ui.KeyVariant, string(Subtle),
		ui.RootStyle(styles.BgColor(ui.TokenPaletteSurfaceSoft), styles.TextColor(ui.TokenPaletteInk)),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Solid),
		ui.RootStyle(styles.BgColor(ui.TokenPaletteFill), styles.TextColor(ui.TokenPaletteOnFill)),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Outline),
		ui.RootStyle(styles.BorderColor(ui.TokenPaletteEdge), styles.TextColor(ui.TokenPaletteInk)),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Surface),
		ui.RootStyle(styles.BgColor(ui.TokenPaletteSurfaceSoft), styles.BorderColor(ui.TokenPaletteSurfaceTint), styles.TextColor(ui.TokenPaletteInk)),
	),

	ui.RecipeVariant(ui.KeySize, string(SizeSm),
		ui.RootStyle(styles.TextXs(), styles.PxBy(value.Rem(0.375)), styles.MinH(4), styles.Gap(1)),
		ui.PartStyle(partCloseTrigger, styles.SizeBy(value.Rem(0.75))),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeMd),
		ui.RootStyle(styles.TextXs(), styles.PxBy(value.Rem(0.375)), styles.MinH(5), styles.Gap(1)),
		ui.PartStyle(partCloseTrigger, styles.SizeBy(value.Rem(0.875))),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeLg),
		ui.RootStyle(styles.TextSm(), styles.Px(2), styles.MinH(6), styles.GapBy(value.Rem(0.375))),
		ui.PartStyle(partCloseTrigger, styles.SizeBy(value.Rem(1))),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeXl),
		ui.RootStyle(styles.TextSm(), styles.PxBy(value.Rem(0.625)), styles.MinH(8), styles.GapBy(value.Rem(0.375))),
		ui.PartStyle(partCloseTrigger, styles.SizeBy(value.Rem(1.25))),
	),

	ui.RecipeDefault(ui.KeyVariant, string(Surface)),
	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
)
