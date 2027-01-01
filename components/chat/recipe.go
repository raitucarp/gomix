package chat

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the chat's default look: its frame, header, log and day
// dividers. Apps can extend it.
var recipe = ui.NewRecipe("chat",
	ui.RecipeBase(
		ui.RootStyle(
			styles.Flex(), styles.FlexCol(), styles.MinH(0), styles.MinW(0), styles.OverflowHidden(), styles.RoundedXl(),
			styles.BgColor(ui.TokenSurface), styles.TextColor(ui.TokenInk),
		),
		ui.PartStyle(partHeader,
			styles.Flex(), styles.FlexNone(), styles.ItemsCenter(), styles.Gap(3), styles.Px(4), styles.Py(3),
			styles.BorderB(), styles.BorderColor(ui.TokenEdge), styles.FontSemibold(),
		),
		ui.PartStyle(partLog,
			styles.Flex(), styles.FlexCol(), styles.Gap(4), styles.Grow(), styles.MinH(0), styles.P(4),
			styles.OverflowYAuto(), styles.OverscrollContain(),
			styles.FocusVisible(styles.OutlineSolid(), ui.OutlineWidth(2), styles.OutlineColor(ui.TokenHalo), styles.OutlineOffset(value.Number(-2))),
		),
		ui.PartStyle(partDivider,
			styles.Flex(), styles.ItemsCenter(), styles.Gap(3), styles.TextXs(), styles.FontMedium(), styles.TextColor(ui.TokenInkSoft),
		),
		ui.PartStyle(partDividerLine, styles.Grow(), styles.H(0), styles.BorderT(), styles.BorderColor(ui.TokenEdge)),
		ui.PartStyle(partDividerLabel, styles.FlexNone()),
	),

	ui.RecipeVariant(ui.KeyVariant, string(Outline),
		ui.RootStyle(styles.Border(), styles.BorderColor(ui.TokenEdge)),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Elevated),
		ui.RootStyle(styles.BgColor(ui.TokenSurfaceCard), styles.ShadowMd()),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Borderless),
		ui.RootStyle(styles.RoundedNone()),
	),

	ui.RecipeDefault(ui.KeyVariant, string(Outline)),
)
