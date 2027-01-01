package marquee

import (
	"embed"
	"github.com/raitucarp/gomix/components/internal/behavior"
)

// animations holds the marquee's keyframes and the rules that run them.
//
//go:embed animations
var animations embed.FS

func init() {
	behavior.RegisterAnimations("marquee", animations)
}
