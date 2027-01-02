package load_more

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/element"
)

// EndComponent closes a list that has nothing more to load.
type EndComponent struct {
	element *element.HtmlElement
}

// End says there is nothing more to load, announced to assistive
// technology. A server sends it in place of the last Root.
func End() *EndComponent {
	tag := element.Div(element.Translation(messages.Messages.NothingMoreToLoad())).Element()
	recipe.Part(tag, partEnd)
	tag.RoleStatus()
	return &EndComponent{element: tag}
}

// ListItem renders the end as a list item.
func (end *EndComponent) ListItem() *EndComponent {
	end.element.ChangeTagName("li")
	return end
}

// Element returns the end's element.
func (end *EndComponent) Element() *element.HtmlElement { return end.element }

// Component returns the end for utility styles.
func (end *EndComponent) Component() *components.Comp { return &components.Comp{El: end.element} }
