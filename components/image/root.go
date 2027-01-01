package image

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/glyph"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"strconv"
)

// RootComponent is an image: a frame holding the picture and, optionally,
// a fallback.
type RootComponent struct {
	element  *element.HtmlElement
	picture  *element.HtmlElement
	fallback *element.HtmlElement
}

// Root renders the picture at source, described by alternative for
// readers who cannot see it. Give an empty alternative for a purely
// decorative picture. The picture loads lazily, when it nears the
// viewport.
func Root(source string, alternative string) *RootComponent {
	frame := element.Span().Element()
	recipe.Part(frame, ui.RootPart)
	picture := element.Img().Src(source).Alt(alternative).Loading(element.LoadingLazy).Element()
	picture.AddAttribute("decoding", "async")
	recipe.Part(picture, partPicture)
	frame.Children(picture)
	return &RootComponent{element: frame, picture: picture}
}

// Fit sets how the picture fills its frame; it covers the frame by default.
func (image *RootComponent) Fit(fit Fit) *RootComponent {
	recipe.Set(image.element, keyFit, string(fit))
	return image
}

// AspectRatio gives the frame a fixed width-to-height ratio.
func (image *RootComponent) AspectRatio(ratio AspectRatio) *RootComponent {
	recipe.Set(image.element, keyAspectRatio, string(ratio))
	return image
}

// Shape sets the outline of the frame.
func (image *RootComponent) Shape(shape Shape) *RootComponent {
	recipe.Set(image.element, keyShape, string(shape))
	return image
}

// Eager loads the picture with the page and gives it a high fetch
// priority: use it for a picture in view when the page opens.
func (image *RootComponent) Eager() *RootComponent {
	image.picture.AddAttribute("loading", string(element.LoadingEager))
	image.picture.AddAttribute("fetchpriority", "high")
	return image
}

// Dimensions gives the picture's own width and height in pixels, so the
// page keeps its space while it loads.
func (image *RootComponent) Dimensions(width int, height int) *RootComponent {
	image.picture.AddAttribute("width", strconv.Itoa(width))
	image.picture.AddAttribute("height", strconv.Itoa(height))
	return image
}

// Sources offers the same picture at several resolutions, as an img
// srcset ("harbour-640.jpg 640w, harbour-1280.jpg 1280w"); sizes tells
// the browser how wide the image is shown ("(width >= 48rem) 50vw, 100vw").
func (image *RootComponent) Sources(set string, sizes string) *RootComponent {
	image.picture.AddAttribute("srcset", set)
	if sizes != "" {
		image.picture.AddAttribute("sizes", sizes)
	}
	return image
}

// Fallback shows children, or a picture-missing icon when there are none,
// in place of the picture if it fails to load.
func (image *RootComponent) Fallback(children ...components.IsComponent) *RootComponent {
	if image.fallback == nil {
		image.fallback = element.Span().Element()
		recipe.Part(image.fallback, partFallback)
		image.fallback.AddAttribute("aria-hidden", "true")
		image.element.Children(image.fallback)
	}
	if len(children) == 0 {
		image.fallback.Children(glyph.Render(glyph.ImageOff))
	}
	for _, child := range children {
		image.fallback.Children(child.Element())
	}
	return image
}

// Element returns the image's frame.
func (image *RootComponent) Element() *element.HtmlElement { return image.element }

// Component returns the image's frame for utility styles, such as a width.
func (image *RootComponent) Component() *components.Comp { return &components.Comp{El: image.element} }
