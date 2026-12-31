package component

func init() {
	Register(ComponentPage{
		Name:        "ScrollArea",
		Summary:     "A region that scrolls its content natively, with a thin themed scrollbar and keyboard scrolling.",
		AlsoKnownAs: []string{"Scroll view", "Scroller"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicScrollArea),
			Demonstrate("Horizontal", horizontalScrollArea),
			Demonstrate("Scrollbar always shown", scrollAreaVariants),
			Demonstrate("Sizes", scrollAreaSizes),
		},
		Parts: []AnatomyPart{
			Anatomy("ScrollArea", "div", "The scroller: focusable, a region when labelled."),
			Anatomy("content", "div", "Holds what scrolls."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Tab", "Focuses the scroll area."),
			Keystroke("Arrow Up, Arrow Down", "Scrolls a little up or down."),
			Keystroke("Page Up, Page Down, Space", "Scrolls by a screen."),
			Keystroke("Home, End", "Scrolls to the top or the bottom."),
		},
		Accessibility: []string{
			"Scrolling is the browser's own, so touch, the wheel, the keyboard and assistive technology all work without script.",
			"The area is focusable so keyboard users can scroll it. Name it with Label: it becomes a region landmark announced with that name.",
		},
	})
}

func basicScrollArea() IsComponent {
	return ScrollArea(
		Stack(
			StyledText(Text("2.4: Dark mode follows the system setting.")),
			StyledText(Text("2.3: Tables can be sorted by any column.")),
			StyledText(Text("2.2: Exports include the date range.")),
			StyledText(Text("2.1: Search finds archived projects.")),
			StyledText(Text("2.0: A new editor with live preview.")),
			StyledText(Text("1.9: Faster start-up on large workspaces.")),
			StyledText(Text("1.8: Comments can mention teammates.")),
		).Gap(3).Component().Pe(4),
	).MaxHeight(32).Label("Release notes")
}

func horizontalScrollArea() IsComponent {
	return ScrollArea(
		HStack(
			LayoutTile("Monday"), LayoutTile("Tuesday"), LayoutTile("Wednesday"), LayoutTile("Thursday"),
			LayoutTile("Friday"), LayoutTile("Saturday"), LayoutTile("Sunday"),
		).Gap(3).Component().Pb(3),
	).AxisHorizontal().Label("Week")
}

func scrollAreaVariants() IsComponent {
	return ScrollArea(
		Stack(
			StyledText(Text("Step 1: Create a project.")),
			StyledText(Text("Step 2: Add a page.")),
			StyledText(Text("Step 3: Run the dev server.")),
			StyledText(Text("Step 4: Generate the static site.")),
			StyledText(Text("Step 5: Deploy it.")),
		).Gap(3),
	).VariantAlways().MaxHeight(20)
}

func scrollAreaSizes() IsComponent {
	return SimpleGrid(
		ScrollArea(
			Stack(
				StyledText(Text("main.go")), StyledText(Text("pages.go")), StyledText(Text("theme.go")),
				StyledText(Text("layout.go")), StyledText(Text("alias.go")), StyledText(Text("doc.go")),
			).Gap(1),
		).SizeSmall().VariantAlways().Height(20).Label("Files, thin scrollbar"),
		ScrollArea(
			Stack(
				StyledText(Text("main.go")), StyledText(Text("pages.go")), StyledText(Text("theme.go")),
				StyledText(Text("layout.go")), StyledText(Text("alias.go")), StyledText(Text("doc.go")),
			).Gap(1),
		).SizeMedium().VariantAlways().Height(20).Label("Files, regular scrollbar"),
	).Columns(2).Gap(6)
}
