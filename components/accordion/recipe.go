package accordion

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the accordion's default look. Apps can extend it.
var recipe = ui.NewRecipe("accordion",
	ui.RecipeBase(
		ui.RootStyle(styles.WFull()),
		ui.PartStyle(partTrigger,
			styles.Flex(), styles.ItemsCenter(), styles.JustifyBetween(), styles.Gap(2), styles.WFull(),
			styles.ListNone(), styles.CursorPointer(), styles.SelectNone(), styles.FontMedium(),
			styles.TextColor(ui.TokenInk),
			styles.FocusVisible(styles.OutlineColor(ui.TokenPaletteHalo)),
			styles.Aria(styles.SelectorParam("disabled=true"), styles.PointerEventsNone()),
		),
		ui.PartStyle(partIndicator,
			styles.FlexNone(), styles.TransitionTransform(), styles.TextColor(ui.TokenInkSoft),
			styles.In(styles.SelectorParam("details[open] > summary"), styles.ScaleY(-100)),
		),
		ui.PartStyle(partContent, styles.TextColor(ui.TokenInkSoft)),
		ui.PartStyle(partItem,
			styles.Data(styles.SelectorParam("disabled"), styles.Opacity(value.Number(0.5))),
		),
	),

	ui.RecipeVariant(ui.KeyVariant, string(Outline),
		ui.PartStyle(partItem, styles.BorderB(), styles.BorderColor(ui.TokenEdge)),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Subtle),
		ui.PartStyle(partItem, styles.RoundedMd(), styles.Open(styles.BgColor(ui.TokenSurfaceSoft))),
		ui.PartStyle(partTrigger, styles.Px(4)),
		ui.PartStyle(partContent, styles.Px(4)),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Enclosed),
		ui.RootStyle(styles.Border(), styles.BorderColor(ui.TokenEdge), styles.RoundedLg(), styles.OverflowHidden()),
		ui.PartStyle(partItem, styles.BorderB(), styles.BorderColor(ui.TokenEdge), styles.Last(styles.BorderB(value.Number(0)))),
		ui.PartStyle(partTrigger, styles.Px(4)),
		ui.PartStyle(partContent, styles.Px(4)),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Plain)),

	ui.RecipeVariant(ui.KeySize, string(SizeSm),
		ui.PartStyle(partTrigger, styles.Py(2), styles.TextSm()),
		ui.PartStyle(partContent, styles.Pb(3), styles.TextSm()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeMd),
		ui.PartStyle(partTrigger, styles.Py(3), styles.TextBase()),
		ui.PartStyle(partContent, styles.Pb(4), styles.TextBase()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeLg),
		ui.PartStyle(partTrigger, styles.Py(4), styles.TextLg()),
		ui.PartStyle(partContent, styles.Pb(5), styles.TextLg()),
	),

	ui.RecipeDefault(ui.KeyVariant, string(Outline)),
	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
)
