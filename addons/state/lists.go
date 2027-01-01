package state

import (
	"github.com/raitucarp/gomix/addons/hyperscript"
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// Listing is how a list's items are written, made with Each.
type Listing[Item any] struct {
	list  *ListValue[Item]
	build func(item Listed[Item]) components.IsComponent
	key   func(item *Item) any
	empty components.IsComponent
	// prefix starts every item's id, so ids are unique on the page and
	// begin with a letter.
	prefix string
}

// Each writes the component build gives for each item of the list, for
// Lists. Build gives one element for each item.
func (list *ListValue[Item]) Each(build func(item Listed[Item]) components.IsComponent) *Listing[Item] {
	return &Listing[Item]{list: list, build: build}
}

// KeyedBy gives each item's element an id made from field, a field that
// tells items apart. As the list changes, the page pairs old and new
// items by it, so an item that moves keeps its focus, typed text and
// state, as a key does in other frameworks.
func (listing *Listing[Item]) KeyedBy(field func(item *Item) any) *Listing[Item] {
	listing.key = field
	return listing
}

// Empty is written in place of the items while there are none.
func (listing *Listing[Item]) Empty(component components.IsComponent) *Listing[Item] {
	listing.empty = component
	return listing
}

// Lister is how a list's items are written, made with Each.
type Lister interface {
	writeInto(reactions *Reactions)
}

// Lists makes the component's children the list's items, written as
// Each says, and keeps them in step with the list. The server writes the
// starting items, so the page reads before any script runs. As the list
// changes, the page fills a template with it and morphs the component's
// children to match, changing only what differs.
//
// The template is the component's first child: a script element, which
// HTML allows inside any element, lists and tables too.
func (reactions *Reactions) Lists(listing Lister) *Reactions {
	listing.writeInto(reactions)
	return reactions
}

func (listing *Listing[Item]) writeInto(reactions *Reactions) {
	listing.prefix = hyperscript.GeneratedName("Key") + "-"
	template := hyperscript.NewTemplate()
	items := template.Parameter()
	loop := hyperscript.TemplateFor(items, func(item hyperscript.Value) []hyperscript.TemplatePart {
		return []hyperscript.TemplatePart{hyperscript.Markup(listing.write(Listed[Item]{list: listing.list, read: item}))}
	})
	if listing.empty != nil {
		loop.Else(hyperscript.Markup(listing.empty))
	}
	template.Content(loop)

	holder := reactions.Element()
	takeChildren(holder.GetNode())
	holder.Children(template)
	for index := range listing.list.items {
		holder.Children(listing.write(Listed[Item]{list: listing.list, item: &listing.list.items[index]}))
	}
	if len(listing.list.items) == 0 && listing.empty != nil {
		holder.Children(listing.empty)
	}

	reference := hyperscript.Element(template)
	reactions.Follows(
		hyperscript.Render(template, hyperscript.Passing(items, listing.list)),
		hyperscript.Morph(hyperscript.Me(), reference.Property(hyperscript.PropertyOuterHtml).Plus(hyperscript.It())),
	)
}

// write builds an item's element and gives it its key.
func (listing *Listing[Item]) write(item Listed[Item]) components.IsComponent {
	written := listing.build(item)
	requireElement(written, "an item of Each")
	if listing.key != nil {
		written.Element().Id(element.ElementIdentifier(listing.prefix + item.Text(listing.key)))
	}
	return written
}
