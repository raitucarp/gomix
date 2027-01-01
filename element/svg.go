package element

import (
	"fmt"
	"strconv"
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

// Width sets the width of the drawing, in CSS pixels.
func (s *svg) Width(width int) *svg {
	s.el.AddAttribute("width", strconv.Itoa(width))
	return s
}

// Height sets the height of the drawing, in CSS pixels.
func (s *svg) Height(height int) *svg {
	s.el.AddAttribute("height", strconv.Itoa(height))
	return s
}

// PreserveAspectRatio sets where the view box sits in the drawing's box
// when their shapes differ, or that it stretches to fill it:
// PreserveAspectRatioXMidYMid(), PreserveAspectRatioNone().
func (s *svg) PreserveAspectRatio(alignment AspectRatioAlignment) *svg {
	_, fit, _ := strings.Cut(s.el.GetAttribute("preserveAspectRatio"), " ")
	return s.aspectRatio(string(alignment), fit)
}

// AspectRatioFit sets whether the view box fits inside the drawing's box
// or covers it, when the two differ in shape: AspectRatioFitSlice().
func (s *svg) AspectRatioFit(fit AspectRatioFit) *svg {
	alignment, _, _ := strings.Cut(s.el.GetAttribute("preserveAspectRatio"), " ")
	if alignment == "" {
		alignment = string(AspectRatioAlignmentXMidYMid)
	}
	return s.aspectRatio(alignment, string(fit))
}

// aspectRatio writes preserveAspectRatio from its alignment and its fit,
// which may be empty.
func (s *svg) aspectRatio(alignment string, fit string) *svg {
	value := alignment
	if fit != "" {
		value += " " + fit
	}
	s.el.AddAttribute("preserveAspectRatio", value)
	return s
}
