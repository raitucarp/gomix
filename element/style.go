package element

import "golang.org/x/net/html"

type styl struct {
	el *HtmlElement
}

// Media applies the stylesheet only on devices that match query:
// Media().Print().
func (s *styl) Media(query MediaQuery) *styl {
	s.el.AddAttribute("media", query.String())
	return s
}

func (s *styl) InsideHead()           {}
func (s *styl) Element() *HtmlElement { return s.el }
func (s *styl) Render() string        { return s.el.Render() }

func Style(text string) *styl {
	el := &HtmlElement{
		node: &html.Node{
			Type: html.ElementNode,
			Data: "style",
			FirstChild: &html.Node{
				Type: html.TextNode,
				Data: text,
			},
		},
	}

	t := &styl{el: el}

	return t
}

// Blocking holds the page's rendering back until the stylesheet has been
// applied.
func (s *styl) Blocking() *styl {
	s.el.AddAttribute("blocking", "render")
	return s
}
