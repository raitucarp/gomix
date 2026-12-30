package three

// LightNode is a light.
type LightNode struct {
	transform[*LightNode]
}

func newLight(kind string) *LightNode {
	light := &LightNode{}
	light.transform = transform[*LightNode]{node: &nodeDescription{Kind: kind}, self: light}
	return light
}

// AmbientLight lights every surface evenly, from no direction.
func AmbientLight() *LightNode { return newLight("ambientLight") }

// DirectionalLight lights the scene in parallel rays, like the sun, from
// its position towards the centre.
func DirectionalLight() *LightNode { return newLight("directionalLight") }

// PointLight shines in every direction from its position, like a bulb.
func PointLight() *LightNode { return newLight("pointLight") }

// SpotLight shines a cone from its position towards the centre.
func SpotLight() *LightNode { return newLight("spotLight") }

// HemisphereLight lights from above in one colour and from below in
// GroundColor, like the sky over the ground.
func HemisphereLight() *LightNode { return newLight("hemisphereLight") }

// Color colours the light in CSS hex, such as "#ffeedd"; white unless set.
func (light *LightNode) Color(hex string) *LightNode {
	light.node.Color = &colorDescription{Hex: hex}
	return light
}

// Hue colours the light in a palette hue.
func (light *LightNode) Hue(hue Hue) *LightNode {
	light.node.Color = &colorDescription{Hue: hue}
	return light
}

// GroundColor is the colour a HemisphereLight lights from below, in CSS
// hex.
func (light *LightNode) GroundColor(hex string) *LightNode {
	light.node.GroundColor = &colorDescription{Hex: hex}
	return light
}

// Intensity sets how bright the light is; 1 unless set.
func (light *LightNode) Intensity(intensity float64) *LightNode {
	light.node.Intensity = &intensity
	return light
}
