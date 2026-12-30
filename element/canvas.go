package element

import (
	"golang.org/x/net/html"
	"strconv"
)

type canvas struct {
	el *HtmlElement
}

func (c *canvas) Component()            {}
func (c *canvas) isHtml()               {}
func (c *canvas) Element() *HtmlElement { return c.el }
func (c *canvas) Render() string        { return c.el.Render() }

func Canvas(message string) *canvas {
	el := &HtmlElement{
		node: &html.Node{
			Type: html.ElementNode,
			Data: "canvas",
		},
	}

	el.Children(Text(message))
	c := &canvas{el: el}
	return c
}

// Width sets the width of the canvas's drawing surface, in CSS pixels.
func (c *canvas) Width(width int) *canvas {
	c.el.AddAttribute("width", strconv.Itoa(width))
	return c
}

// Height sets the height of the canvas's drawing surface, in CSS pixels.
func (c *canvas) Height(height int) *canvas {
	c.el.AddAttribute("height", strconv.Itoa(height))
	return c
}
