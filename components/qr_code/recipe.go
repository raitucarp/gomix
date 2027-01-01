package qr_code

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the QR code's default look: dark modules on a light ground in
// every theme, which every scanner reads. Apps can extend it.
var recipe = ui.NewRecipe("qr-code",
	ui.RecipeBase(
		ui.RootStyle(styles.Relative(), styles.InlineFlex(), styles.FlexNone(), styles.BgWhite(), styles.TextBlack(), styles.MaxWFull()),
		ui.PartStyle(partFrame, styles.Block(), styles.WFull(), styles.HAuto(), styles.FillCurrent()),
		ui.PartStyle(partOverlay,
			styles.Absolute(), styles.Inset(0), styles.Flex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.PointerEventsNone(),
			styles.DirectChildren(styles.BgWhite(), styles.PBy(value.Rem(0.25)), styles.RoundedMd()),
		),
		ui.PartStyle(partDownloadButton,
			styles.InlineFlex(), styles.ItemsCenter(), styles.Gap(2), styles.TextSm(), styles.FontMedium(), styles.TextColor(ui.TokenPaletteInk),
			styles.Underline(), styles.UnderlineOffset(2),
			styles.FocusVisible(styles.OutlineSolid(), styles.OutlineColor(ui.TokenPaletteHalo)),
		),
	),

	ui.RecipeVariant(ui.KeySize, string(Size2xs), ui.RootStyle(styles.W(10))),
	ui.RecipeVariant(ui.KeySize, string(SizeXs), ui.RootStyle(styles.W(16))),
	ui.RecipeVariant(ui.KeySize, string(SizeSm), ui.RootStyle(styles.W(20))),
	ui.RecipeVariant(ui.KeySize, string(SizeMd), ui.RootStyle(styles.W(28))),
	ui.RecipeVariant(ui.KeySize, string(SizeLg), ui.RootStyle(styles.W(40))),
	ui.RecipeVariant(ui.KeySize, string(SizeXl), ui.RootStyle(styles.W(52))),
	ui.RecipeVariant(ui.KeySize, string(Size2xl), ui.RootStyle(styles.W(64))),
	ui.RecipeVariant(ui.KeySize, string(SizeFull), ui.RootStyle(styles.WFull())),

	ui.RecipeVariant(keyFill, fillPalette, ui.RootStyle(styles.TextColor(ui.TokenPaletteFill))),

	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
)
