package tooltip

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the tooltip's default look. Apps can extend it.
var recipe = ui.NewRecipe("tooltip",
	ui.RecipeBase(
		ui.RootStyle(styles.Contents()),
		ui.PartStyle(partTrigger,
			styles.InlineFlex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.Gap(2), styles.H(10), styles.Px(4),
			styles.Border(), styles.BorderColor(ui.TokenEdge), styles.RoundedMd(), styles.BgColor(ui.TokenSurface), styles.TextColor(ui.TokenInk),
			styles.TextSm(), styles.FontMedium(), styles.CursorPointer(), styles.SelectNone(), styles.WhitespaceNowrap(),
			styles.Hover(styles.BgColor(ui.TokenSurfaceSoft)),
			styles.FocusVisible(styles.OutlineColor(ui.TokenHalo)),
		),
		ui.PartStyle(partPositioner,
			styles.Border(value.Number(0)), styles.P(2), styles.BgTransparent(), styles.OverflowVisible(), styles.InsetAuto(),
			styles.TransitionOpacity(), styles.Duration(100),
			styles.Starting(styles.Open(styles.Opacity(value.Number(0)))),
		),
		ui.PartStyle(partContent,
			styles.Relative(), styles.MaxWXs(), styles.Px(2), styles.Py(1), styles.RoundedMd(), styles.ShadowMd(),
			styles.BgColor(ui.TokenSurfaceInverse), styles.BorderColor(ui.TokenSurfaceInverse), styles.TextColor(ui.TokenInkInverse),
			styles.TextXs(), styles.FontMedium(),
		),
	),
)
