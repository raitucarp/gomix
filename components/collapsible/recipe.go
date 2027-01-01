package collapsible

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the collapsible's default look. Apps can extend it.
//
// The section's box is the details element's details-content
// pseudo-element. With interpolate-size it can transition between no
// height and its natural height; content-visibility is switched discretely
// at the end of closing, so the section stays visible while it slides shut.
var recipe = ui.NewRecipe("collapsible",
	ui.RecipeBase(
		ui.RootStyle(
			styles.CSSProperty("interpolate-size", "allow-keywords"),
			styles.DetailsContent(
				styles.HValueBy(value.Number(0)), styles.OverflowYClip(),
				styles.Transition(value.Literal("height, content-visibility")), styles.TransitionDiscrete(), styles.Duration(200), styles.Ease(value.Literal("ease-out")),
			),
			styles.Open(styles.DetailsContent(styles.HAuto())),
			styles.MotionReduce(styles.DetailsContent(styles.TransitionNone())),
		),
		ui.PartStyle(partTrigger,
			styles.Flex(), styles.ItemsCenter(), styles.Gap(2), styles.ListNone(), styles.CursorPointer(), styles.SelectNone(),
			styles.FontMedium(), styles.TextColor(ui.TokenInk), styles.RoundedSm(),
			styles.FocusVisible(styles.OutlineColor(ui.TokenPaletteHalo)),
			styles.Aria(styles.SelectorParam("disabled=true"), styles.PointerEventsNone(), styles.Opacity(value.Number(0.5))),
		),
		ui.PartStyle(partIndicator,
			styles.FlexNone(), styles.TransitionTransform(), styles.TextColor(ui.TokenInkSoft),
			styles.In(styles.SelectorParam("details[open] > summary"), styles.ScaleY(-100)),
			styles.MotionReduce(styles.TransitionNone()),
		),
		ui.PartStyle(partContent, styles.Pt(2)),
	),
)
