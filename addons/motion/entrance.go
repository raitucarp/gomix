package motion

// Entrance is how an element appears when it scrolls into view.
type Entrance string

const (
	EntranceFade           Entrance = "fade"
	EntranceRise           Entrance = "rise"
	EntranceDrop           Entrance = "drop"
	EntranceSlideFromStart Entrance = "slide-from-start"
	EntranceSlideFromEnd   Entrance = "slide-from-end"
	EntranceZoom           Entrance = "zoom"
	EntranceBlur           Entrance = "blur"
	EntranceFlip           Entrance = "flip"
	EntrancePop            Entrance = "pop"
)

// Entrance plays an entrance when the element scrolls into view, once
// unless Repeat says otherwise.
func (effects *Effects) Entrance(entrance Entrance) *Effects {
	return effects.set(entranceAttribute, string(entrance))
}
