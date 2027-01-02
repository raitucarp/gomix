package timeline

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the timeline's default look. Apps can extend it.
var recipe = ui.NewRecipe("timeline",
	ui.RecipeBase(
		ui.RootStyle(styles.Flex(), styles.FlexCol(), styles.WFull(), styles.ListNone(), styles.P(0), styles.M(0)),
		ui.PartStyle(partItem, styles.Grid(), styles.Relative(), styles.ItemsStart(), styles.Gap(4), styles.GridColumnTracks(value.Auto(), value.FreeSpace(1))),
		ui.PartStyle(partConnector, styles.Relative(), styles.Flex(), styles.FlexCol(), styles.ItemsCenter(), styles.SelfStretch(), styles.ColStart(1), styles.RowStart(1)),
		ui.PartStyle(partSeparator,
			styles.Absolute(), styles.Top(0), styles.Bottom(0), styles.WPx(), styles.BgColor(ui.TokenEdge),
			styles.In(styles.SelectorParam(".gomix-timeline__item:last-child"), styles.Hidden()),
		),
		ui.PartStyle(partIndicator,
			styles.Relative(), styles.Z(1), styles.Flex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.FlexNone(),
			styles.Rounded(value.Px(9999)), styles.FontMedium(),
		),
		ui.PartStyle(partContent, styles.Flex(), styles.FlexCol(), styles.Gap(1), styles.MinW(0), styles.ColStart(2), styles.RowStart(1)),
		ui.PartStyle(partTitle, styles.Flex(), styles.ItemsCenter(), styles.GapBy(value.Rem(0.375)), styles.FontMedium(), styles.TextColor(ui.TokenInk)),
		ui.PartStyle(partDescription, styles.TextColor(ui.TokenInkSoft), styles.TextSm()),
	),

	ui.RecipeVariant(ui.KeyVariant, string(Solid),
		ui.PartStyle(partIndicator, styles.BgColor(ui.TokenPaletteFill), styles.TextColor(ui.TokenPaletteOnFill)),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Subtle),
		ui.PartStyle(partIndicator, styles.BgColor(ui.TokenPaletteSurfaceTint), styles.TextColor(ui.TokenPaletteInk)),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Outline),
		ui.PartStyle(partIndicator, styles.BgColor(ui.TokenSurface), styles.Border(), styles.BorderColor(ui.TokenPaletteEdge), styles.TextColor(ui.TokenPaletteInk)),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Plain),
		ui.PartStyle(partIndicator, styles.BgColor(ui.TokenSurface), styles.TextColor(ui.TokenPaletteInk)),
	),

	ui.RecipeVariant(ui.KeySize, string(SizeSm),
		ui.PartStyle(partIndicator, styles.SizeBy(value.Rem(1)), styles.TextXs()),
		ui.PartStyle(partContent, styles.Pb(4), styles.TextXs()),
		ui.PartStyle(partTitle, styles.TextXs()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeMd),
		ui.PartStyle(partIndicator, styles.SizeBy(value.Rem(1.25)), styles.TextXs()),
		ui.PartStyle(partContent, styles.Pb(6), styles.TextSm()),
		ui.PartStyle(partTitle, styles.TextSm()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeLg),
		ui.PartStyle(partIndicator, styles.SizeBy(value.Rem(1.75)), styles.TextSm()),
		ui.PartStyle(partContent, styles.Pb(8), styles.TextSm()),
		ui.PartStyle(partTitle, styles.TextSm()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeXl),
		ui.PartStyle(partIndicator, styles.SizeBy(value.Rem(2.25)), styles.TextSm()),
		ui.PartStyle(partContent, styles.Pb(8), styles.TextBase()),
		ui.PartStyle(partTitle, styles.TextBase()),
	),

	ui.RecipeVariant(keyShowLastSeparator, on,
		ui.PartStyle(partSeparator, styles.In(styles.SelectorParam(".gomix-timeline__item:last-child"), styles.Block())),
	),

	// An item with content before the line, and every item of an
	// alternating timeline, uses three columns: before, line, after.
	ui.RecipeBase(
		ui.PartStyle(partItem, styles.Data(styles.SelectorParam("before"), styles.GridColumnTracks(value.FreeSpace(1), value.Auto(), value.FreeSpace(1)))),
		ui.PartStyle(partConnector, styles.In(styles.SelectorParam(".gomix-timeline__item[data-before]"), styles.ColStart(2))),
		ui.PartStyle(partContent,
			styles.In(styles.SelectorParam(".gomix-timeline__item[data-before]"), styles.ColStart(3)),
			styles.Data(styles.SelectorParam("before"), styles.ColStart(1), styles.TextEnd(), styles.ItemsEnd()),
		),
	),
	ui.RecipeVariant(keyAlternating, on,
		ui.PartStyle(partItem, styles.GridColumnTracks(value.FreeSpace(1), value.Auto(), value.FreeSpace(1))),
		ui.PartStyle(partConnector, styles.ColStart(2)),
		ui.PartStyle(partContent, styles.ColStart(3)),
		ui.PartStyle(partContent,
			styles.In(styles.SelectorParam(".gomix-timeline__item:nth-child(even)"), styles.ColStart(1), styles.TextEnd(), styles.ItemsEnd()),
		),
	),

	ui.RecipeDefault(ui.KeyVariant, string(Solid)),
	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
)
