package element

import (
	"strconv"

	"golang.org/x/net/html"
)

type source struct {
	el *HtmlElement
}

// Media makes the picture choose this source only for readers whose
// device matches query: Media().PrefersDark().
func (s *source) Media(query MediaQuery) *source {
	s.el.AddAttribute("media", query.String())
	return s
}

// Sizes says how wide the source's image shows, so the browser can pick
// from SrcSet.
func (s *source) Sizes(sizes SourceSizes) *source {
	s.el.AddAttribute("sizes", sizes.String())
	return s
}

func (s *source) Src(url string) *source {
	s.el.AddAttribute("src", url)
	return s
}

// SrcSet offers the source's image at several widths or pixel densities.
func (s *source) SrcSet(set SourceSet) *source {
	s.el.AddAttribute("srcset", set.String())
	return s
}

// Type says the kind of file the source is, so the browser can skip one
// it cannot play.
func (s *source) Type(mediaType MediaType) *source {
	s.el.AddAttribute("type", string(mediaType))
	return s
}

func (s *source) Element() *HtmlElement { return s.el }
func (s *source) Render() string        { return s.el.Render() }

func Source() *source {
	el := &HtmlElement{
		node: &html.Node{
			Type: html.ElementNode,
			Data: "source",
		},
	}

	s := &source{el: el}

	return s
}

// Width sets the width of the source's image, in CSS pixels.
func (s *source) Width(width int) *source {
	s.el.AddAttribute("width", strconv.Itoa(width))
	return s
}

// Height sets the height of the source's image, in CSS pixels.
func (s *source) Height(height int) *source {
	s.el.AddAttribute("height", strconv.Itoa(height))
	return s
}
