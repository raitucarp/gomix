package link

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the link's default look: the palette's text colour, with an
// underline set clear of the letters.
var recipe = ui.NewRecipe("link",
	ui.RecipeBase(
		ui.RootStyle(
			styles.TextColor(ui.TokenPaletteInk), styles.UnderlineOffset(3), styles.CursorPointer(), styles.RoundedXs(),
			styles.TransitionColors(),
			styles.FocusVisible(styles.Outline(value.Literal("2px")), styles.OutlineSolid(), styles.OutlineColor(ui.TokenPaletteHalo), styles.OutlineOffset(value.Literal("2px"))),
			ui.StateCurrent(styles.FontSemibold()),
		),
		ui.PartStyle(partExternalIndicator, styles.InlineBlock(), styles.Ms(1), styles.AlignMiddle()),
		// OverflowHidden repairs SrOnly, which sets overflow to an invalid value.
		ui.PartStyle(partExternalHint, styles.SrOnly(), styles.OverflowHidden()),
	),

	ui.RecipeVariant(ui.KeyVariant, string(Plain),
		ui.RootStyle(styles.NoUnderline(), styles.Hover(styles.Underline())),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Underlined),
		ui.RootStyle(styles.Underline(), styles.DecorColorBy(ui.TokenPaletteEdge), styles.Hover(styles.DecorColorBy(value.Literal("currentColor")))),
	),

	ui.RecipeDefault(ui.KeyVariant, string(Plain)),
)
