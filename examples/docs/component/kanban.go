package component

func init() {
	Register(ComponentPage{
		Name:        "Kanban",
		Summary:     "A board of columns whose cards move by dragging or by keyboard, each move saved on the server.",
		AlsoKnownAs: []string{"Kanban board", "Task board", "Sortable columns"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicKanban),
			Demonstrate("Saved on the server", savedKanban),
			Demonstrate("Cards with more detail", detailedKanban),
		},
		Parts: []AnatomyPart{
			Anatomy("Kanban", "div", "The board, a region with its keyboard instructions and a live region that says each move."),
			Anatomy("KanbanColumn", "section", "A column known to the server by its identifier: its title over a list of cards in order."),
			Anatomy("KanbanCard", "li", "A focusable card known to the server by its identifier, with its title and content."),
			Anatomy("move form", "form", "With SaveTo, a small form on each card that moves it to the end of another column without JavaScript."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Space, Enter", "Picks up the focused card, or drops the card being moved."),
			Keystroke("Arrow Up, Arrow Down", "Moves the picked-up card within its column."),
			Keystroke("Arrow Left, Arrow Right", "Moves the picked-up card to the column beside it."),
			Keystroke("Escape", "Puts the card back where it was."),
		},
		Accessibility: []string{
			"Every card is focusable and is described by the board's instructions, so moving by keyboard is as complete as dragging.",
			"The board's live region says each step of a move: the card picked up, where it is now and where it was dropped.",
			"A drop posts the card, its column and its place to the board's address, through htmx when it is on the page; without JavaScript each card's form posts the same fields.",
		},
	})
}

func basicKanban() IsComponent {
	return Kanban(
		KanbanColumn("todo", "To do",
			KanbanCard("41", "Write the release notes"),
			KanbanCard("42", "Fix the login page", Text("Reported twice this week.")),
		),
		KanbanColumn("doing", "In progress",
			KanbanCard("43", "Translate the settings page"),
		),
		KanbanColumn("done", "Done"),
	).Id("sprint-board").Label("Sprint 12")
}

func savedKanban() IsComponent {
	return Kanban(
		KanbanColumn("backlog", "Backlog",
			KanbanCard("7", "Dark mode for charts"),
			KanbanCard("8", "Export to CSV"),
		),
		KanbanColumn("review", "In review",
			KanbanCard("9", "Keyboard shortcuts"),
		),
		KanbanColumn("shipped", "Shipped",
			KanbanCard("6", "Search by tag"),
		),
	).Id("roadmap-board").Label("Roadmap").SaveTo("/board/moves")
}

func detailedKanban() IsComponent {
	return Kanban(
		KanbanColumn("new", "New",
			KanbanCard("101", "Broken image on the pricing page",
				HStack(Badge(Text("Bug")).PaletteRed(), Avatar("Grace Hopper").SizeExtraSmall()).Gap(2),
			),
		),
		KanbanColumn("planned", "Planned",
			KanbanCard("102", "Invite colleagues by link",
				HStack(Badge(Text("Feature")).PaletteTeal(), Avatar("Ada Lovelace").SizeExtraSmall()).Gap(2),
			),
		),
	).Id("issue-board").Label("Issues")
}
