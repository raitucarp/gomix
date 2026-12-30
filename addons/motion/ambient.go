package motion

// Ambient is a gentle movement an element repeats for as long as it shows.
type Ambient string

const (
	AmbientFloat   Ambient = "float"
	AmbientPulse   Ambient = "pulse"
	AmbientSpin    Ambient = "spin"
	AmbientBreathe Ambient = "breathe"
	AmbientSway    Ambient = "sway"
)

// Ambient keeps the element moving gently.
func (effects *Effects) Ambient(ambient Ambient) *Effects {
	return effects.set(ambientAttribute, string(ambient))
}
