package element

import (
	"slices"
	"strings"

	"github.com/raitucarp/gomix/value"
)

// SourceSizes says how wide an image from a SourceSet shows, so the
// browser can fetch the smallest one that fills it. Start one with
// Sizes():
//
//	Sizes().When(Media().MinimumWidth(value.Rem(48)), value.ViewportWidth(50)).Otherwise(value.ViewportWidth(100))
//
// Sizes are a value: chaining makes new ones and leaves the old as they
// were.
type SourceSizes struct {
	automatic bool
	entries   []string
	otherwise string
}

// Sizes starts an empty list of sizes.
func Sizes() SourceSizes { return SourceSizes{} }

// When adds the width the image shows at while condition holds. The
// browser takes the first condition that holds. A condition here names no
// device: leave Screen and Print out of it.
func (sizes SourceSizes) When(condition MediaQuery, width value.Value) SourceSizes {
	sizes.entries = append(slices.Clip(sizes.entries), condition.String()+" "+width.Value())
	return sizes
}

// Otherwise sets the width the image shows at when no condition holds.
func (sizes SourceSizes) Otherwise(width value.Value) SourceSizes {
	sizes.otherwise = width.Value()
	return sizes
}

// Automatic lets the browser take the width from the page's layout, which
// it can for an image that loads lazily. The other sizes stay for
// browsers that cannot.
func (sizes SourceSizes) Automatic() SourceSizes {
	sizes.automatic = true
	return sizes
}

// String writes the sizes as a sizes attribute takes them.
func (sizes SourceSizes) String() string {
	var written []string
	if sizes.automatic {
		written = append(written, "auto")
	}
	written = append(written, sizes.entries...)
	if sizes.otherwise != "" {
		written = append(written, sizes.otherwise)
	}
	return strings.Join(written, ", ")
}
