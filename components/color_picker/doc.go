// Package color_picker renders a colour picker.
//
// The picker has a saturation and brightness area, hue and alpha sliders,
// inputs for each channel of the colour in hex, rgb or hsl, an eyedropper
// where the browser has one, and preset swatches. It opens from a trigger
// in a popover, or sits inline.
//
// A native colour input underlies it, so the field submits and works
// without JavaScript (as a hex colour without alpha). The behaviour script
// hides the native input and submits the colour in the chosen format.
//
//	ColorPicker().Name("brand").DefaultValue("#eb5e41").Label("Brand colour")
//	ColorPicker().Name("overlay").DefaultValue("#00000080").FormatRgb().Inline().
//		Swatches("#ef4444", "#22c55e", "#3b82f6")
package color_picker

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph,components/internal/messages -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
