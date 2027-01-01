package skipnav

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
)

// recipe is the skip link's look. Apps can extend it.
var recipe = ui.NewRecipe("skip-nav",
	ui.RecipeBase(
		ui.RootStyle(
			styles.SrOnly(), styles.OverflowHidden(), // SrOnly writes no valid overflow value
			styles.Focus(
				styles.NotSrOnly(), styles.Fixed(), styles.Top(4), styles.Start(4), styles.Z(9999),
				styles.Px(4), styles.Py(2), styles.RoundedMd(), styles.ShadowLg(), styles.FontMedium(), styles.NoUnderline(),
				styles.BgColor(ui.TokenPaletteFill), styles.TextColor(ui.TokenPaletteOnFill),
				styles.OutlineColor(ui.TokenPaletteHalo),
			),
		),
		ui.PartStyle(partContent, styles.Focus(styles.OutlineNone())),
	),
)
