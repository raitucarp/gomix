package marquee

import "embed"

// animations holds the marquee's keyframes and the rules that run them.
//
//go:embed animations
var animations embed.FS

func init() {
	RegisterAnimations("marquee", animations)
}
