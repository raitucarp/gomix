package element

import "golang.org/x/net/html"

type dialog struct {
	el *HtmlElement
}

func (d *dialog) Open() *dialog {
	d.el.AddAttributeBool("open")
	return d
}

func (d *dialog) Component()            {}
func (d *dialog) isHtml()               {}
func (d *dialog) Element() *HtmlElement { return d.el }
func (d *dialog) Render() string        { return d.el.Render() }

func Dialog(children ...IsElement) *dialog {
	el := &HtmlElement{
		node: &html.Node{
			Type: html.ElementNode,
			Data: "dialog",
		},
	}

	el.Children(children...)
	d := &dialog{el: el}
	return d
}

// DialogClosedBy is how a dialog may be closed.
type DialogClosedBy string

const (
	// ClosedByAny closes the dialog on a close request or a click outside it.
	ClosedByAny DialogClosedBy = "any"
	// ClosedByCloseRequest closes the dialog on a close request, such as Escape.
	ClosedByCloseRequest DialogClosedBy = "closerequest"
	// ClosedByNone closes the dialog only from a script or a button.
	ClosedByNone DialogClosedBy = "none"
)

// ClosedBy sets how the dialog may be closed.
func (d *dialog) ClosedBy(closedBy DialogClosedBy) *dialog {
	d.el.AddAttribute("closedby", string(closedBy))
	return d
}
