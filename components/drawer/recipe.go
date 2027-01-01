package drawer

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the drawer's default look. Apps can extend it.
//
// The positioner is the dialog element, pinned to an edge; the content
// part inside it is the panel.
var recipe = ui.NewRecipe("drawer",
	ui.RecipeBase(
		ui.RootStyle(styles.Contents()),
		ui.PartStyle(partTrigger, buttonLook()...),
		ui.PartStyle(partPositioner,
			styles.Border(value.Number(0)), styles.P(0), styles.M(0), styles.BgTransparent(), styles.TextColor(ui.TokenInk), styles.OverflowVisible(),
			styles.MaxWNone(), styles.MaxHNone(),
			styles.Open(styles.Flex(), styles.FlexCol()),
			styles.Backdrop(styles.BgTransparent()),
			styles.Data(styles.SelectorParam("backdrop"), styles.Backdrop(styles.BgColor(ui.TokenSurfaceScrim))),
			// The slide comes from the placement variants; the fade keeps
			// the opening visible where the slide does not apply.
			styles.Transition(), styles.Duration(250), styles.EaseOut(),
			styles.Open(styles.Opacity(value.Number(1))),
			styles.Starting(styles.Open(styles.Opacity(value.Number(0)))),
		),
		ui.PartStyle(partContent,
			styles.Relative(), styles.Flex(), styles.FlexCol(), styles.WFull(), styles.HFull(), styles.MinH(0),
			styles.BgColor(ui.TokenSurfaceCard), styles.ShadowLg(),
		),
		ui.PartStyle(partHeader, styles.Flex(), styles.FlexCol(), styles.Gap(1), styles.Px(6), styles.Pt(6), styles.Pb(4), styles.Pe(12)),
		ui.PartStyle(partTitle, styles.M(0), styles.TextLg(), styles.FontSemibold(), styles.TextColor(ui.TokenInk)),
		ui.PartStyle(partDescription, styles.M(0), styles.TextSm(), styles.TextColor(ui.TokenInkSoft)),
		ui.PartStyle(partBody, styles.Px(6), styles.Pb(6), styles.FlexAuto(), styles.MinH(0), styles.OverflowYAuto()),
		ui.PartStyle(partFooter, styles.Flex(), styles.ItemsCenter(), styles.JustifyEnd(), styles.Gap(3), styles.Px(6), styles.Py(4), styles.BorderT(), styles.BorderColor(ui.TokenEdgeFaint)),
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

	ui.RecipeVariant(keyPlacement, string(PlacementStart),
		ui.PartStyle(partPositioner, styles.InsetY(0), styles.Start(0), styles.EndAuto(), styles.HFull(), styles.WFull(),
			styles.Starting(styles.Open(styles.NegTranslateXFull()))),
	),
	ui.RecipeVariant(keyPlacement, string(PlacementEnd),
		ui.PartStyle(partPositioner, styles.InsetY(0), styles.End(0), styles.StartAuto(), styles.HFull(), styles.WFull(),
			styles.Starting(styles.Open(styles.TranslateXFull()))),
	),
	ui.RecipeVariant(keyPlacement, string(PlacementTop),
		ui.PartStyle(partPositioner, styles.InsetX(0), styles.Top(0), styles.BottomAuto(), styles.WFull(), styles.HAuto(),
			styles.Starting(styles.Open(styles.NegTranslateYFull()))),
	),
	ui.RecipeVariant(keyPlacement, string(PlacementBottom),
		ui.PartStyle(partPositioner, styles.InsetX(0), styles.Bottom(0), styles.TopAuto(), styles.WFull(), styles.HAuto(),
			styles.Starting(styles.Open(styles.TranslateYFull()))),
	),

	ui.RecipeVariant(ui.KeySize, string(SizeXs), ui.PartStyle(partPositioner, styles.MaxWXs())),
	ui.RecipeVariant(ui.KeySize, string(SizeSm), ui.PartStyle(partPositioner, styles.MaxWMd())),
	ui.RecipeVariant(ui.KeySize, string(SizeMd), ui.PartStyle(partPositioner, styles.MaxWLg())),
	ui.RecipeVariant(ui.KeySize, string(SizeLg), ui.PartStyle(partPositioner, styles.MaxW2xl())),
	ui.RecipeVariant(ui.KeySize, string(SizeXl), ui.PartStyle(partPositioner, styles.MaxW4xl())),
	ui.RecipeVariant(ui.KeySize, string(SizeFull), ui.PartStyle(partPositioner, styles.WFull(), styles.HFull(), styles.MaxWNone())),

	// A drawer on the top or bottom edge spans the viewport's width.
	ui.RecipeCompound(map[ui.VariantKey]string{keyPlacement: string(PlacementTop)}, ui.PartStyle(partPositioner, styles.MaxWNone())),
	ui.RecipeCompound(map[ui.VariantKey]string{keyPlacement: string(PlacementBottom)}, ui.PartStyle(partPositioner, styles.MaxWNone())),

	dockVariant(DockSm, styles.Sm),
	dockVariant(DockMd, styles.Md),
	dockVariant(DockLg, styles.Lg),
	dockVariant(DockXl, styles.Xl),
	dockVariant(Dock2xl, styles.TwoXl),

	ui.RecipeDefault(keyPlacement, string(PlacementEnd)),
	ui.RecipeDefault(ui.KeySize, string(SizeXs)),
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
