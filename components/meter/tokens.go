package meter

import "github.com/raitucarp/gomix/components/ui"

// The colours stylesheet.css paints the gauge's value in, by how good the
// value is.
const (
	tokenOptimum    ui.Token = "meter-optimum"
	tokenSuboptimum ui.Token = "meter-suboptimum"
	tokenCritical   ui.Token = "meter-critical"
)
