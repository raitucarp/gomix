package guide

func loadMore() IsComponent {
	more := actionButton("Load more")
	Htmx(more).Get(htmxMorePath).Target("this").Select("#" + htmxMoreId).SwapOuterHTML().IgnoreTitle()
	return exampleBox(
		Ul(
			listItem("Styling: utility styles on elements"),
			listItem("Palettes: colour scales and semantic tokens"),
			listItem("Recipes: a component's default look"),
		),
		more,
	)
}
