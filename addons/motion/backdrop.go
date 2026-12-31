package motion

// Backdrop is a colourful background painted behind an element's content.
type Backdrop string

const (
	// BackdropAurora drifts soft glows of the blend's hues.
	BackdropAurora Backdrop = "aurora"
	// BackdropMesh is a still wash of the blend's hues.
	BackdropMesh Backdrop = "mesh"
	// BackdropSpotlight lights the spot under the pointer.
	BackdropSpotlight Backdrop = "spotlight"
	// BackdropDots is a fine grid of dots.
	BackdropDots Backdrop = "dots"
	// BackdropGrid is a fine grid of lines that fades at the edges.
	BackdropGrid Backdrop = "grid"
)

// Backdrop paints a background behind the element's content.
func (effects *Effects) Backdrop(backdrop Backdrop) *Effects {
	return effects.set(backdropAttribute, string(backdrop))
}
