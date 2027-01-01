package navigationmenu

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the navigation menu's default look. Apps can extend it.
var recipe = ui.NewRecipe("navigation-menu",
	ui.RecipeBase(
		ui.RootStyle(styles.Relative()),
		ui.PartStyle(partList, styles.Flex(), styles.ItemsCenter(), styles.Gap(1), styles.ListNone(), styles.Ps(0), styles.My(0)),
		ui.PartStyle(partTrigger, entryStyle...),
		ui.PartStyle(partTriggerIndicator,
			styles.FlexNone(), styles.TextColor(ui.TokenInkSoft), styles.TransitionTransform(), styles.Duration(200),
			styles.In(styles.SelectorParam("[data-scope=navigation-menu][aria-expanded=true]"), styles.ScaleY(-100)),
			styles.MotionReduce(styles.TransitionNone()),
		),
		ui.PartStyle(partLink, entryStyle...),
		ui.PartStyle(partLink, styles.Is(styles.SelectorParam("[data-part=link-group] *"), styles.Flex(), styles.FlexCol(), styles.ItemsStart(), styles.JustifyCenter(), styles.Py(2))),
		ui.PartStyle(partContent,
			styles.InsetAuto(), styles.MinW(56), styles.P(2), styles.RoundedLg(), styles.Border(), styles.BorderColor(ui.TokenEdge),
			styles.BgColor(ui.TokenSurfaceCard), styles.TextColor(ui.TokenInk), styles.ShadowLg(),
			styles.In(styles.SelectorParam("[data-part=viewport]"), styles.Border(value.Number(0)), styles.ShadowNone(), styles.BgTransparent(), styles.WMax()),
		),
		ui.PartStyle(partLinkGroup, styles.Grid(), styles.Gap(1)),
		ui.PartStyle(partViewport,
			styles.InsetAuto(), styles.OverflowHidden(), styles.RoundedLg(), styles.Border(), styles.BorderColor(ui.TokenEdge), styles.P(0),
			styles.BgColor(ui.TokenSurfaceCard), styles.TextColor(ui.TokenInk), styles.ShadowLg(),
			styles.Transition(value.Literal("width, height")), styles.Duration(200), styles.Ease(value.Literal("ease-out")),
			styles.MotionReduce(styles.TransitionNone()),
		),
	),

	ui.RecipeVariant(ui.KeyOrientation, string(ui.OrientationVertical),
		ui.PartStyle(partList, styles.FlexCol(), styles.ItemsStretch()),
		ui.PartStyle(partTrigger, styles.JustifyBetween()),
	),

	ui.RecipeVariant(ui.KeyVariant, string(Subtle),
		ui.PartStyle(partTrigger,
			styles.Hover(styles.BgColor(ui.TokenSurfaceTint)), ui.StateExpanded(styles.BgColor(ui.TokenSurfaceTint)),
			ui.StateCurrent(styles.BgColor(ui.TokenPaletteSurfaceSoft), styles.TextColor(ui.TokenPaletteInk)),
		),
		ui.PartStyle(partLink, styles.Hover(styles.BgColor(ui.TokenSurfaceTint)), ui.StateCurrent(styles.BgColor(ui.TokenPaletteSurfaceSoft), styles.TextColor(ui.TokenPaletteInk))),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Solid),
		ui.PartStyle(partTrigger,
			styles.Hover(styles.BgColor(ui.TokenSurfaceTint)),
			ui.StateCurrent(styles.TextColor(ui.TokenPaletteInk)),
			ui.StateExpanded(styles.BgColor(ui.TokenPaletteFill), styles.TextColor(ui.TokenPaletteOnFill)),
		),
		ui.PartStyle(partLink,
			styles.Hover(styles.BgColor(ui.TokenSurfaceTint)),
			ui.StateCurrent(styles.BgColor(ui.TokenPaletteFill), styles.TextColor(ui.TokenPaletteOnFill)),
		),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Plain),
		ui.PartStyle(partTrigger, styles.TextColor(ui.TokenInkSoft), styles.Hover(styles.TextColor(ui.TokenInk)), ui.StateExpanded(styles.TextColor(ui.TokenInk)), ui.StateCurrent(styles.TextColor(ui.TokenPaletteInk))),
		ui.PartStyle(partLink, styles.TextColor(ui.TokenInkSoft), styles.Hover(styles.TextColor(ui.TokenInk)), ui.StateCurrent(styles.TextColor(ui.TokenPaletteInk))),
	),

	ui.RecipeVariant(ui.KeySize, string(SizeSm),
		ui.PartStyle(partTrigger, styles.MinH(8), styles.Px(3), styles.TextSm()),
		ui.PartStyle(partLink, styles.MinH(8), styles.Px(3), styles.TextSm()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeMd),
		ui.PartStyle(partTrigger, styles.MinH(9), styles.Px(4), styles.TextSm()),
		ui.PartStyle(partLink, styles.MinH(9), styles.Px(4), styles.TextSm()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeLg),
		ui.PartStyle(partTrigger, styles.MinH(10), styles.Px(4), styles.TextBase()),
		ui.PartStyle(partLink, styles.MinH(10), styles.Px(4), styles.TextBase()),
	),

	ui.RecipeDefault(ui.KeyVariant, string(Subtle)),
	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
	ui.RecipeDefault(ui.KeyOrientation, string(ui.OrientationHorizontal)),
)

// entryStyle is the look of the triggers and links.
var entryStyle = []styles.ApplyProp{
	styles.InlineFlex(), styles.ItemsCenter(), styles.Gap(2), styles.RoundedMd(), styles.FontMedium(), styles.TextColor(ui.TokenInk),
	styles.BgTransparent(), styles.Border(value.Number(0)), styles.NoUnderline(), styles.CursorPointer(),
	styles.TransitionColors(), styles.Duration(150),
	styles.FocusVisible(styles.OutlineColor(ui.TokenPaletteHalo)),
}
