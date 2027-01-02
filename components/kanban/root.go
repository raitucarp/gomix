package kanban

import (
	"strconv"

	"github.com/raitucarp/gomix/addons/htmx"
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/button"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/components/native_select"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
)

// defaultIdentifier names a board until Id names it; the ids of its parts
// start with it.
const defaultIdentifier = "gomix-kanban"

// RootComponent is a kanban board.
type RootComponent struct {
	element      *element.HtmlElement
	instructions *element.HtmlElement
	saveForm     *element.HtmlElement
	columns      []*ColumnComponent
	identifier   string
	address      string
}

// Root renders a board of columns, with its keyboard instructions and
// the live region that announces moves.
func Root(columns ...*ColumnComponent) *RootComponent {
	instructions := element.P(element.Translation(messages.Messages.DragInstructions())).Element()
	recipe.Part(instructions, partInstructions)

	status := element.Div().Element()
	recipe.Part(status, partStatus)
	status.RoleStatus()
	status.AriaLive(element.AriaLivenessPolite)

	board := element.Div().Element()
	recipe.Part(board, partColumns)
	for _, column := range columns {
		board.Children(column.element)
	}

	root := element.Div(instructions, status, board).Element()
	recipe.Part(root, ui.RootPart)
	root.RoleRegion()
	kanbanData.Attach(root, options{})
	for _, said := range kanbanMessages {
		said.message.Attach(root, said.template)
	}
	kanban := &RootComponent{element: root, instructions: instructions, columns: columns, identifier: defaultIdentifier}
	kanban.wire()
	return kanban
}

// Id names the board; its parts get ids derived from it. Two boards on a
// page need different ids.
func (kanban *RootComponent) Id(identifier element.ElementIdentifier) *RootComponent {
	kanban.identifier = string(identifier)
	kanban.wire()
	return kanban
}

// Label names the board's region.
func (kanban *RootComponent) Label(text string) *RootComponent {
	kanban.element.AddAttribute("aria-label", text)
	return kanban
}

// LabelTranslation names the board's region with a phrase said in the
// page's language.
func (kanban *RootComponent) LabelTranslation(phrase i18n.Phrase) *RootComponent {
	kanban.element.AriaLabelTranslation(phrase)
	return kanban
}

// SaveTo posts every move to address, where ReadMove reads it. Without
// it, cards move on the page alone.
func (kanban *RootComponent) SaveTo(address string) *RootComponent {
	kanban.address = address
	kanban.wire()
	return kanban
}

// wire writes the ids that tie the parts together, and the forms that
// save moves once the board has an address.
func (kanban *RootComponent) wire() {
	instructions := element.ElementIdentifier(kanban.identifier + "-instructions")
	kanban.element.Id(element.ElementIdentifier(kanban.identifier))
	kanban.instructions.Id(instructions)
	for _, column := range kanban.columns {
		heading := element.ElementIdentifier(kanban.identifier + "-column-" + column.identifier)
		column.heading.Id(heading)
		column.element.AriaLabelledBy(heading)
		for _, card := range column.cards {
			card.element.AriaDescribedBy(instructions)
			kanban.writeMoveForm(card, column)
		}
	}
	kanban.writeSaveForm()
}

// writeSaveForm writes the hidden form the script fills and submits on
// each drop.
func (kanban *RootComponent) writeSaveForm() {
	if kanban.saveForm != nil {
		kanban.element.GetNode().RemoveChild(kanban.saveForm.GetNode())
		kanban.saveForm = nil
	}
	if kanban.address == "" {
		return
	}
	save := postForm(kanban.address)
	recipe.Part(save, partSave)
	save.Hidden()
	for _, name := range []string{fieldCard, fieldColumn, fieldPosition} {
		save.Children(hiddenInput(name, ""))
	}
	htmx.Htmx(save).Post(kanban.address).SwapNone()
	kanban.element.Children(save)
	kanban.saveForm = save
}

// writeMoveForm writes a card's form for pages without JavaScript: a
// choice of column and a button that moves the card to its end.
func (kanban *RootComponent) writeMoveForm(card *CardComponent, current *ColumnComponent) {
	if card.moveForm != nil {
		card.element.GetNode().RemoveChild(card.moveForm.GetNode())
		card.moveForm = nil
	}
	if kanban.address == "" {
		return
	}
	var choices []components.IsComponent
	for _, column := range kanban.columns {
		choices = append(choices, native_select.Option(column.identifier, element.Text(column.title)))
	}
	destination := native_select.Root(choices...).Name(fieldColumn).DefaultValue(current.identifier).SizeXs()
	destination.Element().AriaLabelTranslation(messages.Messages.MoveCard(card.title))
	move := postForm(kanban.address)
	recipe.Part(move, partMoveForm)
	moveFormBinding.Bind(move)
	move.Children(
		hiddenInput(fieldCard, card.identifier),
		hiddenInput(fieldPosition, strconv.Itoa(AtTheEnd)),
		destination.Element(),
		button.Root(element.Translation(messages.Messages.MoveCard(card.title))).Type(button.TypeSubmit).SizeXs().VariantOutline().Element(),
	)
	card.element.Children(move)
	card.moveForm = move
}

// postForm is a form that posts to address.
func postForm(address string) *element.HtmlElement {
	form := element.Form().Element()
	form.AddAttribute("method", "post")
	form.AddAttribute("action", address)
	return form
}

// hiddenInput sends value under name without showing it.
func hiddenInput(name, value string) *element.HtmlElement {
	return element.Input().Type(element.HiddenInputType).Name(name).Value(value).Element()
}

// Element returns the board's element.
func (kanban *RootComponent) Element() *element.HtmlElement { return kanban.element }

// Component returns the board for utility styles.
func (kanban *RootComponent) Component() *components.Comp {
	return &components.Comp{El: kanban.element}
}
