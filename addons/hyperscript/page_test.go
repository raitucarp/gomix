package hyperscript

import (
	"strings"

	"github.com/raitucarp/gomix/element"
)

// page writes templates, a component and definitions into one piece of
// HTML, with buttons that use them.
func page() string {
	declared.Store(100)
	people := GlobalVariable()
	list := NewTemplate()
	everyone := list.Parameter()
	list.Content(
		Around(&fixedComponent{element.Ul().Element()}, TemplateFor(everyone, func(person Value) []TemplatePart {
			return []TemplatePart{
				TemplateIf(person.Property(PropertyHidden), TemplateContinue()),
				Markup(&fixedComponent{element.Li(element.Text(Interpolate(person.Property(PropertyFormName)) + " <" + Interpolate(person.Property(PropertyValue)) + ">")).Element()}),
				TemplateIf(person.Property(PropertyValue).IsGreaterThan(Number(2)), Markup(&fixedComponent{element.Strong(element.Text("big")).Element()})).
					Else(Markup(&fixedComponent{element.Span(element.Text("small")).Element()})),
			}
		}).Else(Markup(&fixedComponent{element.P(element.Text("nobody")).Element()}))),
	)
	target := &fixedComponent{element.Div().Element()}
	render := &fixedComponent{element.Button(element.Text("render")).Element()}
	HyperScript(render).On(EventClick,
		Set(people, Array(
			Object(Named(PropertyFormName, Words("Ada & co")), Named(PropertyValue, Number(3))),
			Object(Named(PropertyFormName, Words("hidden")), Named(PropertyHidden, Boolean(true))),
			Object(Named(PropertyFormName, Words("Grace")), Named(PropertyValue, Number(1))),
		)),
		Render(list, Passing(everyone, people)),
		Put(It()).Into(Element(target)),
	)
	empty := &fixedComponent{element.Button(element.Text("render empty")).Element()}
	HyperScript(empty).On(EventClick, Render(list, Passing(everyone, Array())), Put(It()).Into(Element(target)))

	counter := NewComponent()
	start := counter.Input()
	count := DomVariable()
	title := NewSlot()
	increase := &fixedComponent{element.Button(element.Text("+")).Element()}
	HyperScript(increase).On(EventClick, Increment(count))
	shown := &fixedComponent{element.Span(element.Text("Count: " + Interpolate(count))).Element()}
	counter.Content(title.Place(), Markup(increase), Markup(shown), Slot())
	HyperScript(counter).Init(Set(count, start))

	double := NewFunction(1)
	draggable := NewBehavior(1)
	definitions := Definitions(
		double.Def(Return(double.Parameter(0).Times(Number(2)))),
		draggable.Define(On(EventClick, Put(draggable.Parameter(0)).Into(Me()))),
	)
	installed := &fixedComponent{element.Div(element.Text("behaves")).Element()}
	HyperScript(installed).Install(draggable, Words("installed"))
	calls := &fixedComponent{element.Button(element.Text("double")).Element()}
	HyperScript(calls).On(EventClick, Put(double.Call(Number(21))).Into(Me()))
	fade := NewViewTransitionType()
	transitions := &fixedComponent{element.Button(element.Text("transition")).Element()}
	HyperScript(transitions).On(EventClick, StartViewTransition(Put(Words("moved")).Into(Me())).Using(fade))

	parts := []string{
		definitions.Element().Render(),
		list.Render(),
		counter.Render(),
		render.Render(), empty.Render(), target.Render(),
		counter.Use([]InputValue{start.Given(Number(5))}, title.Fill(&fixedComponent{element.Strong(element.Text("First")).Element()}).Element(), element.Text("slotted")).Element().Render(),
		counter.Use([]InputValue{start.Given(Number(10))}).Element().Render(),
		installed.Render(), calls.Render(), transitions.Render(),
	}
	return strings.Join(parts, "\n")
}
