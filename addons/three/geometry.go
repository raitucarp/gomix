package three

// Geometry is the shape of a mesh.
type Geometry struct {
	description geometryDescription
}

func geometry(kind string, arguments ...float64) *Geometry {
	return &Geometry{description: geometryDescription{Kind: kind, Arguments: arguments}}
}

// Box is a box width wide, height high and depth deep.
func Box(width, height, depth float64) *Geometry { return geometry("box", width, height, depth) }

// Sphere is a sphere of the given radius.
func Sphere(radius float64) *Geometry { return geometry("sphere", radius) }

// Plane is a flat rectangle width wide and height high, facing the camera;
// turn it -90 degrees about x to lay it down as a floor.
func Plane(width, height float64) *Geometry { return geometry("plane", width, height) }

// Circle is a flat disc of the given radius.
func Circle(radius float64) *Geometry { return geometry("circle", radius) }

// Ring is a flat ring between an inner and an outer radius.
func Ring(inner, outer float64) *Geometry { return geometry("ring", inner, outer) }

// Cylinder is a cylinder with a top and a bottom radius, height high; give
// the radii different values for a truncated cone.
func Cylinder(top, bottom, height float64) *Geometry {
	return geometry("cylinder", top, bottom, height)
}

// Cone is a cone with a base of the given radius, height high.
func Cone(radius, height float64) *Geometry { return geometry("cone", radius, height) }

// Capsule is a cylinder with rounded ends, of the given radius, length
// long between the ends.
func Capsule(radius, length float64) *Geometry { return geometry("capsule", radius, length) }

// Torus is a ring-shaped tube: radius from the centre to the middle of the
// tube, tube its radius.
func Torus(radius, tube float64) *Geometry { return geometry("torus", radius, tube) }

// TorusKnot is a tube tied in a knot: radius across, tube thick.
func TorusKnot(radius, tube float64) *Geometry { return geometry("torusKnot", radius, tube) }

// Tetrahedron is a solid with four triangular faces.
func Tetrahedron(radius float64) *Geometry { return geometry("tetrahedron", radius) }

// Octahedron is a solid with eight triangular faces.
func Octahedron(radius float64) *Geometry { return geometry("octahedron", radius) }

// Dodecahedron is a solid with twelve pentagonal faces.
func Dodecahedron(radius float64) *Geometry { return geometry("dodecahedron", radius) }

// Icosahedron is a solid with twenty triangular faces.
func Icosahedron(radius float64) *Geometry { return geometry("icosahedron", radius) }
