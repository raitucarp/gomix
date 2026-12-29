// Package button renders a button that triggers an action: Chakra UI's
// Button and Open UI's button.
//
// It is a native button element, or a link styled as a button with
// AsLink. Loading replaces or overlays the label with a spinner and makes
// the button busy and disabled. CommandFor and Command make it an invoker
// that opens dialogs and popovers without any script.
//
//	Button(Text("Save")).VariantOutline().SizeLarge().PaletteBlue()
//	Button(Text("Delete")).StartIcon(RenderGlyph(GlyphClose)).PaletteRed()
//	Button(Text("Open settings")).CommandFor("settings").CommandShowModal()
package button

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/spinner -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
