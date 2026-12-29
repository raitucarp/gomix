package addon

func htmxFetch() IsComponent {
	load := labelledButton("Load the greeting")
	Htmx(load).Get(htmxGreetingPath).Target("#" + htmxResultId)
	load.AddAttribute("hx-select", "#"+htmxGreetingId)
	load.AddAttribute("hx-swap", "innerHTML ignoreTitle:true")
	result := panel(demoRecipe.Part(Span(Text("Nothing loaded yet.")).Element(), demoMarker))
	result.Id(htmxResultId)
	return row(load, result)
}
