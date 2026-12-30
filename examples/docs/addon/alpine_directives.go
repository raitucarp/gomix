package addon

// alpineDirectiveTable lists the methods of the Alpine builder and the
// directive each writes.
func alpineDirectiveTable() *HtmlElement {
	return DataTable(
		[]string{"Method", "Directive", "Takes"},
		[]string{"Data", "x-data", "a data object's name"},
		[]string{"Init", "x-init", "a method to run when the component starts"},
		[]string{"Show", "x-show", "state that shows the element when true"},
		[]string{"If", "x-if", "state that adds the element when true (on a template)"},
		[]string{"Bind", "x-bind:attribute", "an attribute and the state it follows"},
		[]string{"BindObject", "x-bind", "a bind object's name"},
		[]string{"On", "@event", "an event name and a method"},
		[]string{"OnEvent", "@event.modifiers", "an event with modifiers and a method"},
		[]string{"Text", "x-text", "state shown as the element's text"},
		[]string{"Html", "x-html", "an element rendered into the directive"},
		[]string{"Model", "x-model", "state bound both ways to a field"},
		[]string{"Modelable", "x-modelable", "state a parent can bind with Model"},
		[]string{"Effect", "x-effect", "a method to rerun when its state changes"},
		[]string{"Ref", "x-ref", "a name for the element"},
		[]string{"Id", "x-id", "names of ids to scope"},
		[]string{"For, Key", "x-for, :key", "item and index names, the list, and a key (on a template)"},
		[]string{"Transition", "x-transition", "classes for each stage, or none for the default fade"},
		[]string{"Teleport", "x-teleport", "a selector to move the element to"},
		[]string{"Ignore", "x-ignore", "nothing: Alpine skips the element"},
		[]string{"Cloak", "x-cloak", "nothing: hidden until Alpine starts"},
	)
}
