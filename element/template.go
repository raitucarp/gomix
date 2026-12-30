package element

import (
	"golang.org/x/net/html"
)

type template struct {
	el *HtmlElement
}

func (t *template) Element() *HtmlElement { return t.el }
func (t *template) Render() string        { return t.el.Render() }

func Template(children ...IsElement) *template {
	el := &HtmlElement{
		node: &html.Node{
			Type: html.ElementNode,
			Data: "template",
		},
	}

	el.Children(children...)
	t := &template{el: el}

	return t
}

// ShadowRootMode is whether a declarative shadow root is open to scripts
// outside it.
type ShadowRootMode string

const (
	ShadowRootOpen   ShadowRootMode = "open"
	ShadowRootClosed ShadowRootMode = "closed"
)

// ShadowRootMode makes the template a declarative shadow root of its
// parent.
func (t *template) ShadowRootMode(mode ShadowRootMode) *template {
	t.el.AddAttribute("shadowrootmode", string(mode))
	return t
}

// ShadowRootClonable lets the declarative shadow root be cloned.
func (t *template) ShadowRootClonable() *template {
	t.el.AddAttributeBool("shadowrootclonable")
	return t
}

// ShadowRootDelegatesFocus passes focus from the shadow host to the first
// focusable element inside it.
func (t *template) ShadowRootDelegatesFocus() *template {
	t.el.AddAttributeBool("shadowrootdelegatesfocus")
	return t
}

// ShadowRootSerializable lets the declarative shadow root be serialised.
func (t *template) ShadowRootSerializable() *template {
	t.el.AddAttributeBool("shadowrootserializable")
	return t
}
