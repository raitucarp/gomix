package three

// Node is an object a scene or a group holds.
type Node interface {
	describe() *nodeDescription
}

// transform gives an object of type T its place, turn, scale and motion.
// Its methods return the object, so calls chain.
type transform[T any] struct {
	node *nodeDescription
	self T
}

// Position places the object at x, y and z, in scene units; y is up.
func (object transform[T]) Position(x, y, z float64) T {
	object.node.Position = &[3]float64{x, y, z}
	return object.self
}

// Rotation turns the object about the x, y and z axes, in degrees.
func (object transform[T]) Rotation(x, y, z float64) T {
	object.node.Rotation = &[3]float64{x, y, z}
	return object.self
}

// Scale stretches the object along x, y and z; 1 keeps its size.
func (object transform[T]) Scale(x, y, z float64) T {
	object.node.Scale = &[3]float64{x, y, z}
	return object.self
}

// Size scales the object by the same factor along every axis.
func (object transform[T]) Size(factor float64) T {
	return object.Scale(factor, factor, factor)
}

// Spin turns the object without end, about the x, y and z axes, in
// degrees a second.
func (object transform[T]) Spin(x, y, z float64) T {
	object.node.Spin = &[3]float64{x, y, z}
	return object.self
}

// Float bobs the object up and down by height scene units, speed times a
// second.
func (object transform[T]) Float(height, speed float64) T {
	object.node.Float = &floatDescription{Height: height, Speed: speed}
	return object.self
}

// CastShadow lets the object cast shadows, in a scene with Shadows.
func (object transform[T]) CastShadow() T {
	object.node.CastShadow = true
	return object.self
}

// ReceiveShadow lets shadows fall on the object, in a scene with Shadows.
func (object transform[T]) ReceiveShadow() T {
	object.node.ReceiveShadow = true
	return object.self
}

func (object transform[T]) describe() *nodeDescription { return object.node }

// describeAll describes nodes in order.
func describeAll(nodes []Node) []*nodeDescription {
	described := make([]*nodeDescription, len(nodes))
	for index, node := range nodes {
		described[index] = node.describe()
	}
	return described
}
