package component

func init() {
	Register(ComponentPage{
		Name:        "LoadMore",
		Summary:     "The end of a list that loads what comes next: a link to the next page, or infinite scroll.",
		AlsoKnownAs: []string{"Infinite scroll", "Show more", "Load more button"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicLoadMore),
			Demonstrate("Infinite scroll", infiniteLoadMore),
			Demonstrate("Own label", labelledLoadMore),
			Demonstrate("What the server sends next", loadedLoadMore),
			Demonstrate("Nothing more to load", endOfLoadMore),
		},
		Parts: []AnatomyPart{
			Anatomy("LoadMore", "div", "The end of the list; ListItem renders it as an li, to end a ul or ol of your own."),
			Anatomy("trigger", "a", "The link to the next part of the list, saying \"Load more\" unless Label changes it."),
			Anatomy("status", "span", "A polite live region that says how many items just arrived."),
			Anatomy("LoadMoreEnd", "div", "Says there is nothing more to load, in place of the last LoadMore."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Tab", "Moves focus to the link, which infinite scroll keeps too."),
			Keystroke("Enter", "Loads the next part of the list."),
		},
		Accessibility: []string{
			"Without JavaScript the trigger is a plain link to the next page, so every item can still be reached.",
			"With htmx on the page the link fetches the next items and puts them in its own place; the status region announces how many arrived.",
			"Infinite scroll keeps the link, so readers on a keyboard load more by choice rather than by scrolling.",
			"LoadMoreEnd has role=status, so reaching the end of the list is announced.",
		},
	})
}

func basicLoadMore() IsComponent {
	return Stack(
		StyledText(Text("Release notes for version 0.9")),
		StyledText(Text("Writing your first component")),
		StyledText(Text("Themes in depth")),
		LoadMore("/articles?page=2"),
	).Gap(3)
}

func infiniteLoadMore() IsComponent {
	return Stack(
		StyledText(Text("Morning run, 5 km")),
		StyledText(Text("Lunch with the design team")),
		StyledText(Text("Reviewed three pull requests")),
		LoadMore("/activity?page=2").Infinite(),
	).Gap(3)
}

func labelledLoadMore() IsComponent {
	return Stack(
		StyledText(Text("Ada Lovelace commented on your post")),
		StyledText(Text("Grace Hopper started following you")),
		LoadMore("/notifications?before=42").Label("Show older notifications"),
	).Gap(3)
}

func loadedLoadMore() IsComponent {
	return Stack(
		StyledText(Text("Packing for the mountains")),
		StyledText(Text("A week without a phone")),
		StyledText(Text("Bread, slowly")),
		LoadMore("/articles?page=3").Loaded(3),
	).Gap(3)
}

func endOfLoadMore() IsComponent {
	return Stack(
		StyledText(Text("The first post of this blog")),
		StyledText(Text("Why we started")),
		LoadMoreEnd(),
	).Gap(3)
}
