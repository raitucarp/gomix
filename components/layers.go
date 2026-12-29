package components

// Cascade layers of a page stylesheet. Styles outside any layer, such as
// per-element utility styles, override every layer; within gomix, recipes
// override tokens and tokens override the reset.
const (
	LayerReset   = "gomix.reset"
	LayerTokens  = "gomix.tokens"
	LayerRecipes = "gomix.recipes"
)

// LayerOrder declares the order of the layers. A page emits it before any
// other rule whenever it uses layers.
const LayerOrder = "@layer " + LayerReset + "," + LayerTokens + "," + LayerRecipes + ";"
