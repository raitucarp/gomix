package addon

// hyperscriptTable lists every function and method of the hyperscript
// addon.
func hyperscriptTable() *HtmlElement {
	return DataTable(
		[]string{"Function or method", "Writes", "What it does"},
		[]string{"HyperScriptAddon(version)", "", "load hyperscript on every page"},
		[]string{"HyperScriptOn(event, parameters...)", "on click", "start a handler; parameters name event properties, as in on keyup(key)"},
		[]string{"HyperScriptEventClick, HyperScriptEventInput, …", "click", "the HTML events, one constant each"},
		[]string{"HyperScriptEventCustom(name)", "my-event", "any other event"},
		[]string{"Or(event, parameters...)", "or keyup", "another event for the same handler"},
		[]string{"Count(n), Count(first, last)", "click 3, click 2 to 4", "run only on that occurrence of the event, or a range"},
		[]string{"From(expression)", "from #form", "listen on another element"},
		[]string{"DebouncedAt(time), ThrottledAt(time)", "debounced at 500ms", "wait for a pause, or run at most once per interval"},
		[]string{"HyperScriptTimeMilliseconds, HyperScriptTimeSeconds", "500ms, 2s", "a time for the two above"},
		[]string{"Command(command)", "", "what the handler does"},
		[]string{"End()", "end", "close the handler, to write another after it"},
		[]string{"HyperScriptAdd(reference)", "add .active", "add a class, an attribute or styles"},
		[]string{"To(reference), Where(reference)", "to #card", "add to another element; filter what is added to"},
		[]string{"HyperScriptClass(name), InnerHtml()", ".active", "a class; its elements' content"},
		[]string{"HyperScriptAttribute() and its methods", "@disabled", "an attribute, one method per HTML attribute name"},
		[]string{"HyperScriptAttributeOf(HyperScriptMy())", "my.disabled", "an attribute of the element itself"},
		[]string{"HyperScriptCSSObject(key, value...)", "{ color: red }", "styles"},
		[]string{"HyperScriptId(id)", "#card", "an element by id"},
		[]string{"HyperScriptElement(tag), HyperScriptDocumentBody()", "p, document.body", "elements by tag; the body"},
		[]string{"HyperScriptString(value)", "", "the text for the element's underscore attribute"},
		[]string{"HyperScript(script)", "", "a script you already have as text"},
	)
}
