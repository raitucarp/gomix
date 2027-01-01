package breadcrumb

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
)

// recipe is the breadcrumb's default look. Apps can extend it.
var recipe = ui.NewRecipe("breadcrumb",
	ui.RecipeBase(
		ui.PartStyle(partList, styles.Flex(), styles.FlexWrap(), styles.ItemsCenter(), styles.ListNone(), styles.Ps(0), styles.My(0)),
		ui.PartStyle(partItem, styles.InlineFlex(), styles.ItemsCenter()),
		ui.PartStyle(partLink,
			styles.InlineFlex(), styles.ItemsCenter(), styles.RoundedSm(), styles.NoUnderline(),
			styles.TransitionColors(), styles.Duration(150),
			styles.FocusVisible(styles.OutlineColor(ui.TokenPaletteHalo)),
		),
		ui.PartStyle(partCurrentLink, styles.InlineFlex(), styles.ItemsCenter(), styles.TextColor(ui.TokenInk), styles.FontMedium()),
		ui.PartStyle(partSeparator, styles.InlineFlex(), styles.ItemsCenter(), styles.TextColor(ui.TokenInkFaint)),
		ui.PartStyle(partEllipsis, styles.InlineFlex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.TextColor(ui.TokenInkSoft)),
	),

	ui.RecipeVariant(ui.KeyVariant, string(Plain),
		ui.PartStyle(partLink, styles.TextColor(ui.TokenInkSoft), styles.Hover(styles.TextColor(ui.TokenInk))),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Underlined),
		ui.PartStyle(partLink, styles.TextColor(ui.TokenPaletteInk), styles.Underline(), styles.UnderlineOffset(2), styles.Hover(styles.TextColor(ui.TokenInk))),
	),

	ui.RecipeVariant(ui.KeySize, string(SizeSm),
		ui.PartStyle(partList, styles.Gap(1), styles.TextXs()),
		ui.PartStyle(partLink, styles.Gap(1)),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeMd),
		ui.PartStyle(partList, styles.Gap(2), styles.TextSm()),
		ui.PartStyle(partLink, styles.Gap(1)),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeLg),
		ui.PartStyle(partList, styles.Gap(3), styles.TextBase()),
		ui.PartStyle(partLink, styles.Gap(2)),
	),

	ui.RecipeDefault(ui.KeyVariant, string(Plain)),
	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
)
