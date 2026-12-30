package element

import (
	"fmt"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

type svg struct {
	el *HtmlElement
}

func (s *svg) ViewBox(minX, minY, width, height int) *svg {
	s.el.AddAttribute("viewBox", fmt.Sprintf("%d %d %d %d", minX, minY, width, height))
	return s
}

func (s *svg) Component()            {}
func (s *svg) Element() *HtmlElement { return s.el }
func (s *svg) Render() string        { return s.el.Render() }

func SvgString(svgString string) (s *svg, err error) {
	svgEl, quick := parseSvgQuickly(svgString)
	if !quick {
		if svgEl, err = parseSvgFully(svgString); err != nil {
			return
		}
	}

	newAttr := []html.Attribute{}
	for _, attr := range svgEl.Attr {
		if attr.Key != "class" {
			newAttr = append(newAttr, attr)
		}
	}
	svgEl.Attr = newAttr

	s = &svg{el: &HtmlElement{node: svgEl}}
	return s, nil
}

// parseSvgFully parses SVG markup as the HTML parser reads it inside a
// body, and returns its last top-level svg element.
func parseSvgFully(svgString string) (*html.Node, error) {
	nodes, err := html.ParseFragment(strings.NewReader(svgString), &html.Node{
		Type:     html.ElementNode,
		DataAtom: atom.Body,
		Data:     "body",
	})
	if err != nil {
		return nil, err
	}

	svgEl := &html.Node{}
	for _, node := range nodes {
		if node.Data == "svg" {
			svgEl = node
		}
	}
	return svgEl, nil
}

func Svg() *svg {
	el := &HtmlElement{
		node: &html.Node{
			Type: html.ElementNode,
			Data: "svg",
		},
	}

	s := &svg{el: el}
	return s
}
