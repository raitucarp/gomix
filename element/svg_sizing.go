package element

import "github.com/raitucarp/gomix/value"

// SvgFrom gives the builder of an svg element made elsewhere, such as an
// icon's drawing, so its size and view box are set by their methods.
func SvgFrom(drawing *HtmlElement) *svg { return &svg{el: drawing} }

// Size sets the drawing's width and height to one length, as an icon
// that scales with the text around it takes: Size(value.Em(1)).
func (s *svg) Size(length value.Value) *svg {
	s.el.AddAttribute("width", length.Value())
	s.el.AddAttribute("height", length.Value())
	return s
}

// Standalone gives the drawing the SVG namespace, which it needs when it
// is saved or served as a file of its own rather than inside a page.
func (s *svg) Standalone() *svg {
	s.el.AddAttribute("xmlns", "http://www.w3.org/2000/svg")
	return s
}

// ShapeRendering says what the browser favours when it draws the shapes:
// ShapeRenderingCrispEdges() for sharp pixel grids such as a QR code.
func (s *svg) ShapeRendering(rendering ShapeRendering) *svg {
	s.el.AddAttribute("shape-rendering", string(rendering))
	return s
}

// ShapeRendering is what the browser favours when it draws shapes.
type ShapeRendering string

const (
	// ShapeRenderingAuto lets the browser balance speed, sharp edges and
	// precision.
	ShapeRenderingAuto ShapeRendering = "auto"
	// ShapeRenderingOptimizeSpeed favours drawing fast over smooth edges.
	ShapeRenderingOptimizeSpeed ShapeRendering = "optimizeSpeed"
	// ShapeRenderingCrispEdges favours sharp edges, turning off
	// smoothing.
	ShapeRenderingCrispEdges ShapeRendering = "crispEdges"
	// ShapeRenderingGeometricPrecision favours exact shapes over speed.
	ShapeRenderingGeometricPrecision ShapeRendering = "geometricPrecision"
)
