package dialog

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the dialog's default look. Apps can extend it.
//
// The positioner is the dialog element. With the scroll behaviour inside
// it is as wide as the panel and the browser places it, so a click on the
// backdrop is a click outside it. With outside it fills the viewport and
// scrolls, and the content part inside it is the panel.
var recipe = ui.NewRecipe("dialog",
	ui.RecipeBase(
		ui.RootStyle(styles.Contents()),
		ui.PartStyle(partTrigger, buttonLook()...),
		ui.PartStyle(partPositioner,
			styles.Border(value.Number(0)), styles.P(0), styles.BgTransparent(), styles.TextColor(ui.TokenInk), styles.OverflowVisible(), styles.WFull(),
			styles.Open(styles.Flex(), styles.FlexCol()),
			styles.Backdrop(styles.BgTransparent()),
			styles.Data(styles.SelectorParam("backdrop"), styles.Backdrop(styles.BgColor(ui.TokenSurfaceScrim))),
			styles.TransitionOpacity(), styles.Duration(200),
			styles.Open(styles.Opacity(value.Number(1))),
			styles.Starting(styles.Open(styles.Opacity(value.Number(0)))),
		),
		ui.PartStyle(partContent,
			styles.Relative(), styles.Flex(), styles.FlexCol(), styles.WFull(), styles.MinH(0), styles.FlexAuto(),
			styles.BgColor(ui.TokenSurfaceCard), styles.RoundedLg(), styles.ShadowLg(),
		),
		ui.PartStyle(partHeader, styles.Flex(), styles.FlexCol(), styles.Gap(1), styles.Px(6), styles.Pt(6), styles.Pb(4), styles.Pe(12)),
		ui.PartStyle(partTitle, styles.M(0), styles.TextLg(), styles.FontSemibold(), styles.TextColor(ui.TokenInk)),
		ui.PartStyle(partDescription, styles.M(0), styles.TextSm(), styles.TextColor(ui.TokenInkSoft)),
		ui.PartStyle(partBody, styles.Px(6), styles.Pb(6), styles.FlexAuto(), styles.MinH(0), styles.OverflowYAuto()),
		ui.PartStyle(partFooter, styles.Flex(), styles.ItemsCenter(), styles.JustifyEnd(), styles.Gap(3), styles.Px(6), styles.Pb(6)),
		ui.PartStyle(partCloseTrigger,
			styles.Absolute(), styles.Top(3), styles.End(3), styles.InlineFlex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.W(8), styles.H(8),
			styles.Border(value.Number(0)), styles.RoundedMd(), styles.BgTransparent(), styles.TextColor(ui.TokenInkSoft), styles.CursorPointer(),
			styles.Hover(styles.BgColor(ui.TokenSurfaceSoft), styles.TextColor(ui.TokenInk)),
			styles.FocusVisible(styles.OutlineColor(ui.TokenPaletteHalo)),
		),
		ui.PartStyle(partActionTrigger, buttonLook()...),
		ui.PartStyle(partActionTrigger, styles.Data(styles.SelectorParam("variant=solid"),
			styles.BgColor(ui.TokenPaletteFill), styles.BorderColor(ui.TokenPaletteFill), styles.TextColor(ui.TokenPaletteOnFill),
			styles.Hover(styles.BgColor(ui.TokenPaletteFillHover)),
		)),
	),

	ui.RecipeVariant(ui.KeySize, string(SizeXs), panelWidth(styles.MaxWSm())...),
	ui.RecipeVariant(ui.KeySize, string(SizeSm), panelWidth(styles.MaxWMd())...),
	ui.RecipeVariant(ui.KeySize, string(SizeMd), panelWidth(styles.MaxWLg())...),
	ui.RecipeVariant(ui.KeySize, string(SizeLg), panelWidth(styles.MaxW2xl())...),
	ui.RecipeVariant(ui.KeySize, string(SizeXl), panelWidth(styles.MaxW4xl())...),
	ui.RecipeVariant(ui.KeySize, string(SizeCover),
		ui.PartStyle(partPositioner, styles.Inset(10), styles.M(0), styles.WAuto(), styles.HAuto(), styles.MaxWNone(), styles.MaxHNone()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeFull),
		ui.PartStyle(partPositioner, styles.Inset(0), styles.M(0), styles.WFull(), styles.HFull(), styles.MaxWNone(), styles.MaxHNone()),
		ui.PartStyle(partContent, styles.RoundedNone()),
	),

	ui.RecipeVariant(keyPlacement, string(PlacementCenter)),
	ui.RecipeVariant(keyPlacement, string(PlacementTop)),

	ui.RecipeVariant(keyScrollBehavior, string(ScrollBehaviorInside)),
	ui.RecipeVariant(keyScrollBehavior, string(ScrollBehaviorOutside),
		ui.PartStyle(partPositioner,
			styles.Inset(0), styles.M(0), styles.WFull(), styles.HFull(), styles.MaxWNone(), styles.MaxHNone(),
			styles.OverflowYAuto(), styles.Py(16), styles.Px(4), styles.ItemsCenter(),
		),
		ui.PartStyle(partContent, styles.FlexNone()),
		ui.PartStyle(partBody, styles.OverflowVisible()),
	),

	ui.RecipeCompound(map[ui.VariantKey]string{keyScrollBehavior: string(ScrollBehaviorInside), keyPlacement: string(PlacementTop)},
		ui.PartStyle(partPositioner, styles.Mt(16), styles.MaxHBy(value.Calc(value.Subtract(value.Percent(100), value.Rem(8))))),
	),
	ui.RecipeCompound(map[ui.VariantKey]string{keyScrollBehavior: string(ScrollBehaviorInside), ui.KeySize: string(SizeCover)},
		ui.PartStyle(partPositioner, styles.M(0), styles.MaxHNone()),
	),
	ui.RecipeCompound(map[ui.VariantKey]string{keyScrollBehavior: string(ScrollBehaviorInside), ui.KeySize: string(SizeFull)},
		ui.PartStyle(partPositioner, styles.M(0), styles.MaxHNone()),
	),
	ui.RecipeCompound(map[ui.VariantKey]string{keyScrollBehavior: string(ScrollBehaviorOutside), keyPlacement: string(PlacementCenter)},
		ui.PartStyle(partContent, styles.MyAuto()),
	),

	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
	ui.RecipeDefault(keyPlacement, string(PlacementTop)),
	ui.RecipeDefault(keyScrollBehavior, string(ScrollBehaviorInside)),
)

// buttonLook is how the trigger and the action triggers look: an outlined
// button.
func buttonLook() []styles.ApplyProp {
	return []styles.ApplyProp{
		styles.InlineFlex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.Gap(2), styles.H(10), styles.Px(4),
		styles.Border(), styles.BorderColor(ui.TokenEdge), styles.RoundedMd(), styles.BgColor(ui.TokenSurface), styles.TextColor(ui.TokenInk),
		styles.TextSm(), styles.FontMedium(), styles.CursorPointer(), styles.SelectNone(), styles.WhitespaceNowrap(),
		styles.Hover(styles.BgColor(ui.TokenSurfaceSoft)),
		styles.FocusVisible(styles.OutlineColor(ui.TokenPaletteHalo)),
	}
}

// panelWidth limits the panel to a width: the positioner when the body
// scrolls inside, the content when the overlay scrolls.
func panelWidth(width styles.ApplyProp) []ui.PartProps {
	return []ui.PartProps{ui.PartStyle(partPositioner, width), ui.PartStyle(partContent, width)}
}
