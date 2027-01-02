package components

// Cascade layers of a page stylesheet. Styles outside any layer, such as
// per-element utility styles, override every layer; within gomix, recipes
// override tokens, tokens override the reset, and the reset overrides the
// paint a page moves from its drawings' attributes, which yields to every
// style as those attributes did.
const (
	LayerPaint   = "gomix.paint"
	LayerReset   = "gomix.reset"
	LayerTokens  = "gomix.tokens"
	LayerRecipes = "gomix.recipes"
	// LayerAccessibility holds what keeps components usable whatever the
	// reader's settings, such as forced-colours mode, so no recipe rule
	// can override it.
	LayerAccessibility = "gomix.accessibility"
)

// LayerOrder declares the order of the layers. A page emits it before any
// other rule whenever it uses layers.
const LayerOrder = "@layer " + LayerPaint + "," + LayerReset + "," + LayerTokens + "," + LayerRecipes + "," + LayerAccessibility + ";"
