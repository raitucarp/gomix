package hero

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the hero's default look. Apps can extend it.
var recipe = ui.NewRecipe("hero",
	ui.RecipeBase(
		ui.RootStyle(styles.BoxBorder(), styles.WFull(), styles.Grid(), styles.Gap(10), styles.ItemsCenter()),
		ui.PartStyle(partContent, styles.Flex(), styles.FlexCol(), styles.Gap(4)),
		ui.PartStyle(partEyebrow, styles.M(0), styles.TextSm(), styles.FontSemibold(), styles.TextColor(ui.TokenPaletteInk)),
		ui.PartStyle(partTitle, styles.M(0), styles.FontBold(), styles.LeadingBy(value.Number(1.1)), styles.TextColor(ui.TokenInk), styles.TextBalance()),
		ui.PartStyle(partDescription, styles.M(0), styles.TextColor(ui.TokenInkSoft), styles.MaxW2xl(), styles.TextPretty()),
		ui.PartStyle(partActions, styles.Flex(), styles.FlexWrap(), styles.Gap(3), styles.Mt(2)),
		ui.PartStyle(partMedia, styles.WFull(), styles.MinW(0), styles.DirectChildren(styles.MaxWFull())),
	),

	ui.RecipeVariant(KeyLayout, string(LayoutCentered),
		ui.PartStyle(partContent, styles.ItemsCenter(), styles.TextCenter(), styles.MxAuto(), styles.MaxW3xl()),
		ui.PartStyle(partActions, styles.JustifyCenter()),
		ui.PartStyle(partMedia, styles.MxAuto()),
	),
	ui.RecipeVariant(KeyLayout, string(LayoutSplit),
		ui.RootStyle(styles.Md(styles.GridCols(2), styles.Gap(12))),
		ui.PartStyle(partContent, styles.ItemsStart(), styles.TextStart()),
	),

	ui.RecipeVariant(ui.KeySize, string(SizeSm),
		ui.RootStyle(styles.Py(10)),
		ui.PartStyle(partTitle, styles.Text3xl()),
		ui.PartStyle(partDescription, styles.TextBase()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeMd),
		ui.RootStyle(styles.Py(16)),
		ui.PartStyle(partTitle, styles.Text4xl(), styles.Md(styles.Text5xl())),
		ui.PartStyle(partDescription, styles.TextLg()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeLg),
		ui.RootStyle(styles.Py(24)),
		ui.PartStyle(partTitle, styles.Text5xl(), styles.Md(styles.Text6xl())),
		ui.PartStyle(partDescription, styles.TextXl()),
	),

	ui.RecipeDefault(KeyLayout, string(LayoutCentered)),
	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
)
