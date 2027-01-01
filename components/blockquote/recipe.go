package blockquote

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the quotation's default look.
var recipe = ui.NewRecipe("blockquote",
	ui.RecipeBase(
		ui.RootStyle(styles.M(0), styles.Flex(), styles.FlexCol(), styles.Gap(2), styles.Relative()),
		ui.PartStyle(partContent, styles.M(0), styles.TextColor(ui.TokenInk), styles.Leading(7)),
		ui.PartStyle(partCaption, styles.TextSm(), styles.TextColor(ui.TokenInkSoft)),
		ui.PartStyle(partIcon, styles.Size(6), styles.TextColor(ui.TokenPaletteInk)),
		ui.PartStyle(partCite, styles.Italic(), styles.TextColor(ui.TokenInk)),
	),

	ui.RecipeVariant(ui.KeyVariant, string(Subtle),
		ui.RootStyle(styles.Px(5), styles.BorderS(value.Literal("4px")), styles.BorderColor(ui.TokenPaletteSurfaceTint)),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Solid),
		ui.RootStyle(styles.Px(5), styles.BorderS(value.Literal("4px")), styles.BorderColor(ui.TokenPaletteFill)),
		ui.PartStyle(partIcon, styles.TextColor(ui.TokenPaletteFill)),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Plain),
		ui.RootStyle(styles.Px(5)),
		ui.PartStyle(partIcon, styles.TextColor(ui.TokenPaletteFill)),
	),

	ui.RecipeVariant(keyAlign, string(AlignStart), ui.RootStyle(styles.ItemsStart(), styles.TextStart())),
	ui.RecipeVariant(keyAlign, string(AlignCenter), ui.RootStyle(styles.ItemsCenter(), styles.TextCenter())),
	ui.RecipeVariant(keyAlign, string(AlignEnd), ui.RootStyle(styles.ItemsEnd(), styles.TextEnd())),

	ui.RecipeDefault(ui.KeyVariant, string(Subtle)),
	ui.RecipeDefault(keyAlign, string(AlignStart)),
)
