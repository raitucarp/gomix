package element

import (
	"slices"
	"strconv"
	"strings"
)

// SourceSet is the images an img, a picture's source or a preload link
// offers the browser to choose from: one picture at several widths, or at
// several pixel densities. Start one with Sources():
//
//	Sources().Width("/ferry-640.jpg", 640).Width("/ferry-1280.jpg", 1280)
//
// An address holds no space and no comma; encode them as %20 and %2C. A
// set is a value: chaining makes a new one and leaves the old as it was.
type SourceSet struct {
	candidates []string
}

// Sources starts an empty set of images.
func Sources() SourceSet { return SourceSet{} }

// Width adds the image at address, which is width pixels wide. Give the
// element Sizes too, so the browser knows how wide the image shows.
func (set SourceSet) Width(address string, width int) SourceSet {
	return set.with(address + " " + strconv.Itoa(width) + "w")
}

// Density adds the image at address for screens with density device
// pixels for each CSS pixel: 2 for most high-density screens.
func (set SourceSet) Density(address string, density float64) SourceSet {
	return set.with(address + " " + strconv.FormatFloat(density, 'f', -1, 64) + "x")
}

// String writes the set as a srcset attribute takes it.
func (set SourceSet) String() string {
	return strings.Join(set.candidates, ", ")
}

// with adds a candidate, leaving the set it was called on as it was.
func (set SourceSet) with(candidate string) SourceSet {
	set.candidates = append(slices.Clip(set.candidates), candidate)
	return set
}
