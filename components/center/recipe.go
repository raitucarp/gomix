package center

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
)

// recipe is the center's default look. Apps can extend it.
//
// An absolute center centres with auto margins inside zero insets rather
// than a translation, so it stays centred in right-to-left text and leaves
// the translate property free for animations.
var recipe = ui.NewRecipe("center",
	ui.RecipeBase(ui.RootStyle(styles.Flex(), styles.ItemsCenter(), styles.JustifyCenter())),
	ui.RecipeVariant(keyInline, "true", ui.RootStyle(styles.InlineFlex())),

	ui.RecipeVariant(keyAbsolute, string(AbsoluteBoth), ui.RootStyle(styles.Absolute(), styles.Inset(0), styles.MAuto(), styles.WFit(), styles.HFit())),
	ui.RecipeVariant(keyAbsolute, string(AbsoluteHorizontal), ui.RootStyle(styles.Absolute(), styles.InsetX(0), styles.MxAuto(), styles.WFit())),
	ui.RecipeVariant(keyAbsolute, string(AbsoluteVertical), ui.RootStyle(styles.Absolute(), styles.InsetY(0), styles.MyAuto(), styles.HFit())),
)
