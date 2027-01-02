package pin_input

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the pin input's default look.
var recipe = ui.NewRecipe("pin-input",
	ui.RecipeBase(
		ui.RootStyle(styles.InlineFlex(), styles.Gap(2), styles.ItemsCenter(), styles.Data(styles.SelectorParam("attached"), styles.Gap(0))),
		ui.PartStyle(partInput,
			styles.FlexNone(), styles.AppearanceNone(), styles.RoundedMd(), styles.BgTransparent(), styles.P(0),
			styles.TextCenter(), styles.FontMedium(), styles.TabularNums(), styles.TextColor(ui.TokenInk),
			styles.OutlineNone(), styles.TransitionColors(),
			styles.Placeholder(styles.TextColor(ui.TokenInkFaint)),
			styles.Focus(styles.Z(1)),
			styles.Disabled(styles.Opacity(value.Number(0.5)), styles.CursorNotAllowed()),
			ui.StateInvalid(styles.BorderColor(ui.TokenEdgeError)),
			// Attached cells form one bar: square inner corners, shared borders.
			styles.In(styles.SelectorParam("[data-attached]"),
				styles.RoundedNone(), styles.First(styles.RoundedSMd()), styles.Last(styles.RoundedEMd()),
				styles.Not(styles.SelectorParam(":first-child"), styles.MsBy(value.Px(-1))),
			),
		),
	),

	ui.RecipeVariant(ui.KeySize, string(SizeXs), ui.PartStyle(partInput, styles.W(8), styles.H(8), styles.TextXs())),
	ui.RecipeVariant(ui.KeySize, string(SizeSm), ui.PartStyle(partInput, styles.W(9), styles.H(9), styles.TextSm())),
	ui.RecipeVariant(ui.KeySize, string(SizeMd), ui.PartStyle(partInput, styles.W(10), styles.H(10), styles.TextBase())),
	ui.RecipeVariant(ui.KeySize, string(SizeLg), ui.PartStyle(partInput, styles.W(12), styles.H(12), styles.TextLg())),

	ui.RecipeVariant(ui.KeyVariant, string(Outline),
		ui.PartStyle(partInput,
			styles.Border(), styles.BorderColor(ui.TokenEdge), styles.BgColor(ui.TokenSurface),
			styles.Focus(styles.BorderColor(ui.TokenPaletteHalo), focusRing, focusRingColor),
			ui.StateInvalid(styles.Focus(styles.BorderColor(ui.TokenEdgeError), focusRing, errorRingColor)),
		),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Subtle),
		ui.PartStyle(partInput,
			styles.Border(), styles.BorderTransparent(), styles.BgColor(ui.TokenSurfaceTint),
			styles.Focus(styles.BorderColor(ui.TokenPaletteHalo), focusRing, focusRingColor),
			ui.StateInvalid(styles.Focus(styles.BorderColor(ui.TokenEdgeError), focusRing, errorRingColor)),
		),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Flushed),
		ui.PartStyle(partInput,
			styles.BorderB(), styles.BorderColor(ui.TokenEdge), styles.RoundedNone(),
			styles.Focus(styles.BorderColor(ui.TokenPaletteHalo)),
		),
	),

	ui.RecipeDefault(ui.KeyVariant, string(Outline)),
	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
)
