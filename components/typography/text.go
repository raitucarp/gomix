package typography

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

type text struct {
	component *components.Comp
}

// Text renders a paragraph with its default margins reset.
// Additional inline content can be appended with Children.
func Text(content string) *text {
	text := &text{
		component: &components.Comp{
			El: element.P(element.Text(content)).Element(),
		},
	}

	text.component.Me(0).Ms(0).My(0).Mx(0)

	return text
}

func (s *text) Children(children ...components.IsComponent) *text {
	s.component.Children(children...)
	return s
}

func (s *text) Element() *element.HtmlElement {
	return s.component.El
}

func (s *text) Component() *components.Comp {
	return s.component
}
