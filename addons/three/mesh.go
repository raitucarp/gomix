package three

// MeshNode is a geometry drawn in a material.
type MeshNode struct {
	transform[*MeshNode]
}

// Mesh draws a geometry, such as Box or Sphere, in a material, such as
// StandardMaterial.
func Mesh(geometry *Geometry, material *Material) *MeshNode {
	mesh := &MeshNode{}
	mesh.transform = transform[*MeshNode]{
		node: &nodeDescription{Kind: "mesh", Geometry: &geometry.description, Material: &material.description},
		self: mesh,
	}
	return mesh
}

// GroupNode holds objects that move together.
type GroupNode struct {
	transform[*GroupNode]
}

// Group holds objects so they can be placed, turned, scaled and spun as
// one.
func Group(nodes ...Node) *GroupNode {
	group := &GroupNode{}
	group.transform = transform[*GroupNode]{node: &nodeDescription{Kind: "group", Children: describeAll(nodes)}, self: group}
	return group
}

// ModelNode is a glTF model loaded from an address.
type ModelNode struct {
	transform[*ModelNode]
}

// Model loads a glTF or GLB model from an address, such as
// "/models/robot.glb", and adds it to the scene once it arrives.
func Model(address string) *ModelNode {
	model := &ModelNode{}
	model.transform = transform[*ModelNode]{node: &nodeDescription{Kind: "model", Address: address}, self: model}
	return model
}
