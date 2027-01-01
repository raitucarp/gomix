package formatnumber

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
)

// keyTabular is the variant key Tabular sets.
const keyTabular ui.VariantKey = "tabular"

// recipe is a formatted number's look: it never breaks across lines.
// Apps can extend it.
var recipe = ui.NewRecipe("format-number",
	ui.RecipeBase(ui.RootStyle(styles.WhitespaceNowrap())),
	ui.RecipeVariant(keyTabular, "true", ui.RootStyle(styles.TabularNums())),
)
