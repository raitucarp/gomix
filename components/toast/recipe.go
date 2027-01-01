package toast

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the look of toasts and their toaster. Apps can extend it.
var recipe = ui.NewRecipe("toast",
	ui.RecipeBase(
		ui.PartStyle(partGroup,
			styles.Fixed(), styles.Z(100), styles.Flex(), styles.FlexCol(), styles.Gap(3), styles.P(4),
			styles.BoxBorder(), styles.WFull(), styles.MaxWBy(value.Rem(26)), styles.PointerEventsNone(), styles.OutlineNone(),
		),
		ui.RootStyle(
			styles.Flex(), styles.ItemsStart(), styles.Gap(3), styles.P(4), styles.PointerEventsAuto(),
			styles.RoundedLg(), styles.Border(), styles.BorderSolid(), styles.BorderColor(ui.TokenEdge),
			styles.BgColor(ui.TokenSurfaceCard), styles.TextColor(ui.TokenInk), styles.ShadowLg(), styles.TextSm(),
			styles.TransitionAll(), styles.Duration(200),
			styles.Starting(styles.Opacity(value.Number(0))),
			ui.StateClosed(styles.Opacity(value.Number(0))),
		),
		ui.PartStyle(partIndicator,
			styles.InlineFlex(), styles.FlexNone(), styles.W(5), styles.H(5), styles.TextColor(ui.TokenInkInfo),
			styles.DirectChildren(styles.Flex(), styles.WFull(), styles.HFull()),
			styles.AllDescendants(styles.WFull(), styles.HFull()),
			styles.In(styles.SelectorParam(".gomix-toast[data-type=success]"), styles.TextColor(ui.TokenInkSuccess)),
			styles.In(styles.SelectorParam(".gomix-toast[data-type=warning]"), styles.TextColor(ui.TokenInkWarning)),
			styles.In(styles.SelectorParam(".gomix-toast[data-type=error]"), styles.TextColor(ui.TokenInkError)),
			styles.In(styles.SelectorParam(".gomix-toast[data-type=loading]"), styles.TextColor(ui.TokenInkSoft)),
		),
		ui.PartStyle(partContent, styles.Flex(), styles.FlexCol(), styles.Gap(1), styles.FlexBy(value.Number(1)), styles.MinW(0)),
		ui.PartStyle(partTitle, styles.FontSemibold()),
		ui.PartStyle(partDescription, styles.TextColor(ui.TokenInkSoft)),
	),

	ui.RecipeVariant(keyPlacement, string(PlacementTopStart), ui.PartStyle(partGroup, styles.Top(0), styles.Start(0), styles.FlexColReverse())),
	ui.RecipeVariant(keyPlacement, string(PlacementTop), ui.PartStyle(partGroup, styles.Top(0), styles.InsetX(0), styles.MxAuto(), styles.FlexColReverse())),
	ui.RecipeVariant(keyPlacement, string(PlacementTopEnd), ui.PartStyle(partGroup, styles.Top(0), styles.End(0), styles.FlexColReverse())),
	ui.RecipeVariant(keyPlacement, string(PlacementBottomStart), ui.PartStyle(partGroup, styles.Bottom(0), styles.Start(0))),
	ui.RecipeVariant(keyPlacement, string(PlacementBottom), ui.PartStyle(partGroup, styles.Bottom(0), styles.InsetX(0), styles.MxAuto())),
	ui.RecipeVariant(keyPlacement, string(PlacementBottomEnd), ui.PartStyle(partGroup, styles.Bottom(0), styles.End(0))),

	ui.RecipeStylesheet(stylesheet),
)
