package testimonial

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// AuthorComponent is who said the quote.
type AuthorComponent struct {
	element *element.HtmlElement
}

// Author renders who said the quote, as the figure's caption: an Avatar,
// then the Name and Role stacked beside it. Other parts, such as an
// avatar or a company's logo, keep their place before the name.
func Author(parts ...components.IsComponent) *AuthorComponent {
	theElement := element.FigCaption().Element()
	recipe.Part(theElement, partAuthor)
	details := element.Span().Element()
	recipe.Part(details, partDetails)
	for _, part := range parts {
		switch part.(type) {
		case *NameComponent, *RoleComponent:
			details.Children(part.Element())
		default:
			theElement.Children(part.Element())
		}
	}
	theElement.Children(details)
	return &AuthorComponent{element: theElement}
}

// Element returns the author's element.
func (author *AuthorComponent) Element() *element.HtmlElement { return author.element }
