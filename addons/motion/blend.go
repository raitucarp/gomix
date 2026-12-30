package motion

// Blend is the three hues backdrops and gradient text are painted with.
// An element's blend applies to everything inside it.
type Blend string

const (
	// BlendGo is cyan, violet and pink: the default.
	BlendGo Blend = "go"
	// BlendOcean is teal, sky and iris.
	BlendOcean Blend = "ocean"
	// BlendLagoon is sky, teal and mint: the blues and greens of shallow
	// water, with no violet.
	BlendLagoon Blend = "lagoon"
	// BlendSunset is amber, orange and crimson.
	BlendSunset Blend = "sunset"
	// BlendForest is grass, teal and lime.
	BlendForest Blend = "forest"
	// BlendBerry is plum, pink and ruby.
	BlendBerry Blend = "berry"
)

// Blend picks the hues of the element and everything inside it.
func (effects *Effects) Blend(blend Blend) *Effects {
	return effects.set(blendAttribute, string(blend))
}
