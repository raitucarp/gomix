package qr_code

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"strconv"
)

// The defaults of a QR code.
const (
	defaultLabel  = "QR code"
	defaultMargin = 4
)

// RootComponent is a QR code.
type RootComponent struct {
	element *element.HtmlElement
	frame   *element.HtmlElement
	text    string
	level   ErrorCorrection
	margin  int
	grid    *matrix
	encoded bool
}

// Root renders text as a QR code, with medium error correction and a
// quiet zone of four modules unless options set others. Text too long for
// any QR code, more than 2,331 bytes at medium error correction, leaves
// the code empty and marks it data-invalid.
func Root(text string) *RootComponent {
	frame := element.Svg().Element()
	recipe.Part(frame, partFrame)
	frame.Role("img")
	frame.Aria("label", defaultLabel)
	frame.AddAttribute("shape-rendering", "crispEdges")

	element := element.Div(frame).Element()
	recipe.Part(element, ui.RootPart)
	return &RootComponent{element: element, frame: frame, text: text, level: ErrorCorrectionMedium, margin: defaultMargin}
}

// ErrorCorrection sets how much of the code can be damaged or covered and
// still be read. Use ErrorCorrectionHigh under an Overlay.
func (code *RootComponent) ErrorCorrection(level ErrorCorrection) *RootComponent {
	code.level = level
	code.encoded = false
	return code
}

// Margin sets the width of the light quiet zone around the code, in
// modules. Scanners need four; less suits a code with its own light
// frame.
func (code *RootComponent) Margin(modules int) *RootComponent {
	code.margin = max(modules, 0)
	return code
}

// Size sets how wide the code is drawn.
func (code *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(code.element, ui.KeySize, string(size))
	return code
}

// Palette draws the dark modules in the palette's strongest colour. Keep
// it dark, so scanners can still read the code.
func (code *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(code.element, palette)
	recipe.Set(code.element, keyFill, fillPalette)
	return code
}

// Label describes the code for assistive technology, such as where its
// link leads; it is "QR code" by default.
func (code *RootComponent) Label(text string) *RootComponent {
	code.frame.Aria("label", text)
	return code
}

// Overlay shows children, such as a logo, over the centre of the code.
// It covers part of the code, so use ErrorCorrectionHigh with it.
func (code *RootComponent) Overlay(children ...components.IsComponent) *RootComponent {
	overlay := element.Div().Element()
	recipe.Part(overlay, partOverlay)
	overlay.AddAttribute("aria-hidden", "true")
	for _, child := range children {
		overlay.Children(child.Element())
	}
	code.element.Children(overlay)
	return code
}

// Modules returns the code's modules, row by row, dark as true, without
// the quiet zone, or nil if the text is too long.
func (code *RootComponent) Modules() [][]bool {
	if grid := code.encode(); grid != nil {
		return grid.dark
	}
	return nil
}

// encode encodes the text at the current level, once.
func (code *RootComponent) encode() *matrix {
	if !code.encoded {
		code.grid, _ = encode([]byte(code.text), code.level, automaticMask)
		code.encoded = true
	}
	return code.grid
}

// Element returns the code's element, drawn with the current options.
func (code *RootComponent) Element() *element.HtmlElement {
	node := code.frame.GetNode()
	for node.FirstChild != nil {
		node.RemoveChild(node.FirstChild)
	}
	code.element.AddAttribute("data-error-correction", string(code.level))

	grid := code.encode()
	if grid == nil {
		code.element.AddAttributeBool("data-invalid")
		return code.element
	}
	code.element.RemoveAttribute("data-invalid")
	side := grid.size + 2*code.margin
	code.frame.AddAttribute("viewBox", "0 0 "+strconv.Itoa(side)+" "+strconv.Itoa(side))
	pattern := modulePath(grid, code.margin)
	recipe.Part(pattern, partPattern)
	code.frame.Children(pattern)
	return code.element
}

// Component returns the code for utility styles.
func (code *RootComponent) Component() *components.Comp { return &components.Comp{El: code.Element()} }

// modulePath returns a path element that draws the dark modules of grid.
func modulePath(grid *matrix, margin int) *element.HtmlElement {
	path := element.Span().Element()
	path.ChangeTagName("path")
	path.AddAttribute("d", pathData(grid, margin))
	return path
}
