// Package fieldset groups related form controls under a caption: Chakra
// UI's Fieldset, rendered as the native fieldset and legend elements.
//
// A disabled fieldset disables every control inside it, natively, without
// script. Its helper and error texts describe the whole group through
// aria-describedby, and the error text only shows while the fieldset is
// invalid.
//
//	Fieldset(
//		FieldsetLegend(Text("Shipping address")),
//		FieldsetHelperText(Text("Where should we send your order?")),
//		FieldsetContent(
//			Field(FieldLabel(Text("Street")), Input().Name("street")),
//			Field(FieldLabel(Text("City")), Input().Name("city")),
//		),
//	).SizeMedium()
package fieldset

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
