package marquee

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
)

// recipe is the marquee's default layout. Its motion is in
// animations/marquee.css. Apps can extend it.
var recipe = ui.NewRecipe("marquee",
	ui.RecipeBase(
		ui.RootStyle(styles.Relative(), styles.WFull(), styles.MaxWFull(), styles.MinW(0)),
		ui.PartStyle(partViewport, styles.Flex(), styles.WFull(), styles.MinW(0), styles.OverflowHidden(), styles.MotionReduce(styles.OverflowAuto())),
		ui.PartStyle(partContent, styles.Flex(), styles.FlexNone(), styles.MinWMax()),
		ui.PartStyle(partGroup, styles.Flex(), styles.FlexNone(), styles.ItemsCenter(),
			styles.Data(styles.SelectorParam("clone"), styles.MotionReduce(styles.Hidden())),
		),
		ui.PartStyle(partItem, styles.Flex(), styles.FlexNone(), styles.ItemsCenter()),
	),

	ui.RecipeVariant(ui.KeyOrientation, string(ui.OrientationHorizontal),
		ui.PartStyle(partContent, styles.FlexRow()),
		ui.PartStyle(partGroup, styles.FlexRow()),
	),
	ui.RecipeVariant(ui.KeyOrientation, string(ui.OrientationVertical),
		ui.PartStyle(partViewport, styles.FlexCol(), styles.H(64)),
		ui.PartStyle(partContent, styles.FlexCol(), styles.MinWAuto(), styles.WFull()),
		ui.PartStyle(partGroup, styles.FlexCol()),
	),

	ui.RecipeVariant(keySpacing, string(SpacingSm), ui.PartStyle(partGroup, styles.Gap(2))),
	ui.RecipeVariant(keySpacing, string(SpacingMd), ui.PartStyle(partGroup, styles.Gap(4))),
	ui.RecipeVariant(keySpacing, string(SpacingLg), ui.PartStyle(partGroup, styles.Gap(8))),
	ui.RecipeVariant(keySpacing, string(SpacingXl), ui.PartStyle(partGroup, styles.Gap(12))),

	// Each copy ends with the same space as between items, so the second
	// copy follows the first at an even distance.
	ui.RecipeCompound(map[ui.VariantKey]string{ui.KeyOrientation: string(ui.OrientationHorizontal), keySpacing: string(SpacingSm)}, ui.PartStyle(partGroup, styles.Pe(2))),
	ui.RecipeCompound(map[ui.VariantKey]string{ui.KeyOrientation: string(ui.OrientationHorizontal), keySpacing: string(SpacingMd)}, ui.PartStyle(partGroup, styles.Pe(4))),
	ui.RecipeCompound(map[ui.VariantKey]string{ui.KeyOrientation: string(ui.OrientationHorizontal), keySpacing: string(SpacingLg)}, ui.PartStyle(partGroup, styles.Pe(8))),
	ui.RecipeCompound(map[ui.VariantKey]string{ui.KeyOrientation: string(ui.OrientationHorizontal), keySpacing: string(SpacingXl)}, ui.PartStyle(partGroup, styles.Pe(12))),
	ui.RecipeCompound(map[ui.VariantKey]string{ui.KeyOrientation: string(ui.OrientationVertical), keySpacing: string(SpacingSm)}, ui.PartStyle(partGroup, styles.Pb(2))),
	ui.RecipeCompound(map[ui.VariantKey]string{ui.KeyOrientation: string(ui.OrientationVertical), keySpacing: string(SpacingMd)}, ui.PartStyle(partGroup, styles.Pb(4))),
	ui.RecipeCompound(map[ui.VariantKey]string{ui.KeyOrientation: string(ui.OrientationVertical), keySpacing: string(SpacingLg)}, ui.PartStyle(partGroup, styles.Pb(8))),
	ui.RecipeCompound(map[ui.VariantKey]string{ui.KeyOrientation: string(ui.OrientationVertical), keySpacing: string(SpacingXl)}, ui.PartStyle(partGroup, styles.Pb(12))),

	// These keys only reach the parts, where animations/marquee.css reads
	// them.
	ui.RecipeVariant(keyReverse, on),
	ui.RecipeVariant(keyPaused, on),
	ui.RecipeVariant(keyEdges, on),

	ui.RecipeDefault(ui.KeyOrientation, string(ui.OrientationHorizontal)),
	ui.RecipeDefault(keySpacing, string(SpacingMd)),
)
