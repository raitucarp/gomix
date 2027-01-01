package table

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the table's default look. Apps can extend it.
var recipe = ui.NewRecipe("table",
	ui.RecipeBase(
		ui.RootStyle(styles.WFull(), styles.TextStart(), styles.AlignTop(), styles.BorderCollapse(), styles.BorderSpacing(0), styles.TextColor(ui.TokenInk)),
		ui.PartStyle(partScrollArea, styles.Block(), styles.MaxWFull(), styles.OverflowAuto(), styles.Relative()),
		ui.PartStyle(partCaption, styles.TextColor(ui.TokenInkSoft), styles.FontMedium(), styles.TextStart(), styles.CaptionBottom(), styles.Mt(3), styles.TextSm()),
		ui.PartStyle(partColumnHeader, styles.FontMedium(), styles.TextStart(), styles.TextColor(ui.TokenInk)),
		ui.PartStyle(partCell, styles.TextStart()),
		ui.PartStyle(partRow, styles.TransitionColors(), styles.AriaSelected(styles.BgColor(ui.TokenPaletteSurfaceSoft))),
		ui.PartStyle(partColumnHeader,
			styles.Data(styles.SelectorParam(`align="center"`), styles.TextCenter()),
			styles.Data(styles.SelectorParam(`align="end"`), styles.TextEnd()),
			styles.Data(styles.SelectorParam("numeric"), styles.TextEnd(), styles.TabularNums()),
		),
		ui.PartStyle(partCell,
			styles.Data(styles.SelectorParam(`align="center"`), styles.TextCenter()),
			styles.Data(styles.SelectorParam(`align="end"`), styles.TextEnd()),
			styles.Data(styles.SelectorParam("numeric"), styles.TextEnd(), styles.TabularNums()),
		),
	),

	ui.RecipeVariant(ui.KeyVariant, string(Line),
		ui.PartStyle(partColumnHeader, styles.BorderB(), styles.BorderColor(ui.TokenEdge)),
		ui.PartStyle(partCell, styles.BorderB(), styles.BorderColor(ui.TokenEdge)),
		ui.PartStyle(partFooter, styles.BorderT(), styles.BorderColor(ui.TokenEdge)),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Outline),
		ui.RootStyle(styles.Shadow(value.Literal("0 0 0 1px "+ui.TokenEdge.Var()))),
		ui.PartStyle(partHeader, styles.BgColor(ui.TokenSurfaceTint)),
		ui.PartStyle(partColumnHeader, styles.BorderB(), styles.BorderColor(ui.TokenEdge)),
		ui.PartStyle(partRow, styles.BorderB(), styles.BorderColor(ui.TokenEdge), styles.Last(styles.BorderB(value.Number(0)))),
		ui.PartStyle(partFooter, styles.BorderT(), styles.BorderColor(ui.TokenEdge), styles.BgColor(ui.TokenSurfaceSoft)),
	),

	ui.RecipeVariant(ui.KeySize, string(SizeSm),
		ui.PartStyle(partColumnHeader, styles.Px(2), styles.Py(2), styles.TextXs()),
		ui.PartStyle(partCell, styles.Px(2), styles.Py(2), styles.TextSm()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeMd),
		ui.PartStyle(partColumnHeader, styles.Px(3), styles.Py(3), styles.TextSm()),
		ui.PartStyle(partCell, styles.Px(3), styles.Py(3), styles.TextSm()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeLg),
		ui.PartStyle(partColumnHeader, styles.Px(4), styles.PyBy(value.Rem(0.875)), styles.TextBase()),
		ui.PartStyle(partCell, styles.Px(4), styles.PyBy(value.Rem(0.875)), styles.TextBase()),
	),

	ui.RecipeVariant(keyStriped, on,
		ui.PartStyle(partRow, styles.In(styles.SelectorParam(".gomix-table__body"), styles.Odd(styles.BgColor(ui.TokenSurfaceSoft)))),
	),
	ui.RecipeVariant(keyInteractive, on,
		ui.PartStyle(partRow, styles.In(styles.SelectorParam(".gomix-table__body"), styles.Hover(styles.BgColor(ui.TokenSurfaceTint)))),
	),
	ui.RecipeVariant(keyStickyHeader, on,
		ui.PartStyle(partColumnHeader, styles.In(styles.SelectorParam(".gomix-table__header"), styles.Sticky(), styles.Top(0), styles.Z(1), styles.BgColor(ui.TokenSurface))),
	),
	ui.RecipeVariant(keyColumnBorder, on,
		ui.PartStyle(partColumnHeader, styles.BorderE(), styles.BorderColor(ui.TokenEdge), styles.Last(styles.BorderE(value.Number(0)))),
		ui.PartStyle(partCell, styles.BorderE(), styles.BorderColor(ui.TokenEdge), styles.Last(styles.BorderE(value.Number(0)))),
	),

	ui.RecipeCompound(map[ui.VariantKey]string{ui.KeyVariant: string(Outline), keyStickyHeader: on},
		ui.PartStyle(partColumnHeader, styles.In(styles.SelectorParam(".gomix-table__header"), styles.BgColor(ui.TokenSurfaceTint))),
	),

	ui.RecipeDefault(ui.KeyVariant, string(Line)),
	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
)
