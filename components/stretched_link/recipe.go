package stretched_link

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe spreads the stretched link over its box and lifts the box's other
// controls above it. The box shows the focus ring when the link is
// focused, since the link covers it.
var recipe = ui.NewRecipe("stretched-link",
	ui.RecipeBase(
		ui.RootStyle(
			styles.Static(), styles.TextInherit(), styles.NoUnderline(), styles.OutlineNone(),
			styles.Before(styles.Content(value.Literal(`""`)), styles.Absolute(), styles.Inset(0), styles.Z(0), styles.CursorPointer()),
			styles.In(styles.SelectorParam(".gomix-stretched-link__box:hover"), styles.Underline(), styles.UnderlineOffset(3)),
		),
		ui.PartStyle(partBox,
			styles.Relative(),
			styles.AllDescendants(styles.Is(styles.SelectorParam(interactive), styles.Relative(), styles.Z(1))),
			styles.Has(styles.SelectorParam(".gomix-stretched-link:focus-visible"),
				styles.Outline(value.Literal("2px")), styles.OutlineSolid(), styles.OutlineColor(ui.TokenHalo), styles.OutlineOffset(value.Literal("2px")),
			),
		),
	),
)
