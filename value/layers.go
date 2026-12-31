package value

import "strings"

// LayersValue is a comma-separated list of values, such as the layers of a
// background, the first painted on top.
type LayersValue struct {
	layers []Value
}

// Layers lists values for a property that takes several, such as
// background-image, the first on top.
func Layers(layers ...Value) *LayersValue {
	return &LayersValue{layers: layers}
}

func (list *LayersValue) Value() string {
	parts := make([]string, len(list.layers))
	for index, layer := range list.layers {
		parts[index] = layer.Value()
	}
	return strings.Join(parts, ", ")
}
