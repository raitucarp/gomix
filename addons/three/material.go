package three

// Material is how a mesh's surface looks.
type Material struct {
	description materialDescription
}

func material(kind string) *Material {
	return &Material{description: materialDescription{Kind: kind}}
}

// StandardMaterial is a physically based surface: set its Metalness and
// Roughness. It needs light to be seen.
func StandardMaterial() *Material { return material("standard") }

// PhysicalMaterial is a StandardMaterial with more of light's effects,
// such as clear coats; it costs more to draw.
func PhysicalMaterial() *Material { return material("physical") }

// BasicMaterial is a flat colour that light does not change.
func BasicMaterial() *Material { return material("basic") }

// LambertMaterial is a matte surface, cheap to draw.
func LambertMaterial() *Material { return material("lambert") }

// PhongMaterial is a shiny surface with highlights.
func PhongMaterial() *Material { return material("phong") }

// ToonMaterial shades in flat bands, like a cartoon.
func ToonMaterial() *Material { return material("toon") }

// NormalMaterial colours each face by the way it points; it needs no light
// and suits sketches.
func NormalMaterial() *Material { return material("normal") }

// Color colours the surface in CSS hex, such as "#22d3ee".
func (surface *Material) Color(hex string) *Material {
	surface.description.Color = &colorDescription{Hex: hex}
	return surface
}

// Hue colours the surface in a palette hue, which follows the reader's
// colour scheme.
func (surface *Material) Hue(hue Hue) *Material {
	surface.description.Color = &colorDescription{Hue: hue}
	return surface
}

// Glow makes the surface give off light of its own, in CSS hex.
func (surface *Material) Glow(hex string) *Material {
	surface.description.Emissive = &colorDescription{Hex: hex}
	return surface
}

// Metalness sets how metallic a standard or physical surface is, from 0
// to 1.
func (surface *Material) Metalness(metalness float64) *Material {
	surface.description.Metalness = &metalness
	return surface
}

// Roughness sets how rough a standard or physical surface is, from 0, a
// mirror, to 1.
func (surface *Material) Roughness(roughness float64) *Material {
	surface.description.Roughness = &roughness
	return surface
}

// Opacity makes the surface see-through, from 0 to 1.
func (surface *Material) Opacity(opacity float64) *Material {
	surface.description.Opacity = &opacity
	return surface
}

// Wireframe draws only the edges of the geometry's triangles.
func (surface *Material) Wireframe() *Material {
	surface.description.Wireframe = true
	return surface
}

// FlatShading shades each face in one tone, showing the facets.
func (surface *Material) FlatShading() *Material {
	surface.description.FlatShading = true
	return surface
}
