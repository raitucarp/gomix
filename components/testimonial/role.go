package testimonial

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// RoleComponent is what the person does.
type RoleComponent struct {
	element *element.HtmlElement
}

// Role renders what the person does and where, such as their title and
// company.
func Role(children ...components.IsComponent) *RoleComponent {
	return &RoleComponent{element: part(element.Span().Element(), partRole, children)}
}

// Element returns the role's element.
func (role *RoleComponent) Element() *element.HtmlElement { return role.element }
