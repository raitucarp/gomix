package print_document

import (
	_ "embed"

	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
)

// stylesheet holds what utilities cannot write: the named pages with their
// margins and orientation, and the print rules for the content inside a
// document, such as the addresses after links.
//
//go:embed stylesheet.css
var stylesheet string

// recipe is the print document's default look. Apps can extend it.
var recipe = ui.NewRecipe("print-document",
	ui.RecipeBase(
		ui.RootStyle(styles.Block(), styles.Print(styles.TextColor(ui.TokenInk), styles.BgColor(ui.TokenSurface))),
		ui.PartStyle(partPrintOnly, styles.Hidden(), styles.Print(styles.Block())),
		ui.PartStyle(partScreenOnly, styles.Print(styles.Hidden())),
		ui.PartStyle(partPageBreak, styles.Hidden(), styles.Print(styles.Block(), styles.BreakBeforePage())),
		ui.PartStyle(partKeepTogether, styles.Print(styles.BreakInsideAvoid())),
	),
	ui.RecipeVariant(keyMargin, string(MarginNone)),
	ui.RecipeVariant(keyMargin, string(MarginNarrow)),
	ui.RecipeVariant(keyMargin, string(MarginNormal)),
	ui.RecipeVariant(keyMargin, string(MarginWide)),
	ui.RecipeVariant(ui.KeyOrientation, string(Portrait)),
	ui.RecipeVariant(ui.KeyOrientation, string(Landscape)),
	ui.RecipeVariant(keyLinkAddresses, showAddresses),
	ui.RecipeVariant(keyLinkAddresses, hideAddresses),
	ui.RecipeDefault(keyMargin, string(MarginNormal)),
	ui.RecipeDefault(ui.KeyOrientation, string(Portrait)),
	ui.RecipeDefault(keyLinkAddresses, showAddresses),
	ui.RecipeStylesheet(stylesheet),
)
