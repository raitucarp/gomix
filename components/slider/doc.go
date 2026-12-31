// Package slider renders a control for choosing a number, or a range of
// numbers, by dragging along a track.
//
// A single-value slider is a native range input, so it submits, takes the
// keyboard and works without JavaScript; the behaviour script only draws
// the track, the filled range and the thumb under it. A range slider is two
// native range inputs that submit both ends under one name; the script
// replaces them on screen with two keyboard-operable thumbs on one track,
// writing every change back to the inputs. Without JavaScript the range
// slider shows the two native inputs.
//
//	Slider().Name("volume").Label("Volume").DefaultValue(40).ShowValue()
//	Slider().Name("price").DefaultValue(20, 80).Step(5).Marks(0, 50, 100)
package slider

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph,components/internal/messages -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
