package toggle_tip

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the toggle tip's default look. Apps can extend it.
var recipe = ui.NewRecipe("toggle-tip",
	ui.RecipeBase(
		ui.RootStyle(styles.Contents()),
		ui.PartStyle(partTrigger,
			styles.InlineFlex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.Gap(1), styles.P(1), styles.Border(value.Number(0)), styles.RoundedFull(),
			styles.BgTransparent(), styles.TextColor(ui.TokenInkSoft), styles.CursorPointer(), styles.AlignMiddle(),
			styles.Hover(styles.TextColor(ui.TokenInk), styles.BgColor(ui.TokenSurfaceSoft)),
			styles.FocusVisible(styles.OutlineColor(ui.TokenPaletteHalo)),
		),
		ui.PartStyle(partPositioner,
			styles.Border(value.Number(0)), styles.P(2), styles.BgTransparent(), styles.OverflowVisible(), styles.InsetAuto(),
			styles.TransitionOpacity(), styles.Duration(100),
			styles.Starting(styles.Open(styles.Opacity(value.Number(0)))),
		),
		ui.PartStyle(partContent,
			styles.Block(), styles.Relative(), styles.RoundedMd(), styles.ShadowMd(),
			styles.BgColor(ui.TokenSurfaceInverse), styles.BorderColor(ui.TokenSurfaceInverse), styles.TextColor(ui.TokenInkInverse), styles.FontMedium(),
		),
	),

	ui.RecipeVariant(ui.KeySize, string(SizeXs),
		ui.PartStyle(partTrigger, styles.TextXs()),
		ui.PartStyle(partContent, styles.MaxW3xs(), styles.Px(2), styles.Py(1), styles.TextXs()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeSm),
		ui.PartStyle(partTrigger, styles.TextSm()),
		ui.PartStyle(partContent, styles.MaxW2xs(), styles.Px(2), styles.Py(1), styles.TextXs()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeMd),
		ui.PartStyle(partTrigger, styles.TextBase()),
		ui.PartStyle(partContent, styles.MaxWXs(), styles.Px(3), styles.Py(2), styles.TextSm()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeLg),
		ui.PartStyle(partTrigger, styles.TextLg()),
		ui.PartStyle(partContent, styles.MaxWSm(), styles.Px(4), styles.Py(3), styles.TextBase()),
	),

	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
)
