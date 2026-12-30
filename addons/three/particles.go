package three

// ParticlesNode is a cloud of points, scattered at random inside a
// sphere.
type ParticlesNode struct {
	transform[*ParticlesNode]
}

// Particles scatters count points at random inside a sphere of the given
// radius: stars, dust or snow. Spin turns the whole cloud.
func Particles(count int, radius float64) *ParticlesNode {
	particles := &ParticlesNode{}
	particles.transform = transform[*ParticlesNode]{
		node: &nodeDescription{Kind: "particles", Count: count, Radius: radius, Size: 0.03},
		self: particles,
	}
	return particles
}

// Color draws the points in a CSS hex colour, such as "#ffffff".
func (particles *ParticlesNode) Color(hex string) *ParticlesNode {
	particles.node.Color = &colorDescription{Hex: hex}
	return particles
}

// Hue draws the points in a palette hue.
func (particles *ParticlesNode) Hue(hue Hue) *ParticlesNode {
	particles.node.Color = &colorDescription{Hue: hue}
	return particles
}

// PointSize sets how large each point is, in scene units; 0.03 unless
// set.
func (particles *ParticlesNode) PointSize(size float64) *ParticlesNode {
	particles.node.Size = size
	return particles
}
