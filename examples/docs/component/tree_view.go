package component

func init() {
	Register(ComponentPage{
		Name:        "TreeView",
		Summary:     "A tree of nested items that open and close, such as folders and files.",
		AlsoKnownAs: []string{"Tree", "Tree (WAI-ARIA)", "Outline view", "File tree"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicTreeView),
			Demonstrate("Several at once", multipleTreeView),
			Demonstrate("Checkboxes", checkboxTreeView),
			Demonstrate("Variants", treeViewVariants),
			Demonstrate("Sizes", treeViewSizes),
		},
		Parts: []AnatomyPart{
			Anatomy("TreeView", "div, ul", "Holds the label, the tree and the hidden inputs that submit the selection."),
			Anatomy("TreeViewItem", "li", "One item: a row with a chevron, optional checkbox and icon, and its label; given children, a branch holding them."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Arrow Down, Arrow Up", "Moves focus to the next or previous visible item."),
			Keystroke("Arrow Right", "Opens a closed branch, or moves into an open one."),
			Keystroke("Arrow Left", "Closes an open branch, or moves to the parent item."),
			Keystroke("Home, End", "Moves focus to the first or last visible item."),
			Keystroke("Enter, Space", "Selects the focused item; Space toggles it in a multiple tree, and checks it in a tree with checkboxes."),
			Keystroke("Shift + Arrow", "Moves focus and adds the item it lands on, in a multiple tree."),
			Keystroke("*", "Opens every branch beside the focused item."),
			Keystroke("Control + A", "Selects every visible item, in a multiple tree."),
			Keystroke("Letters", "Moves focus to the next item starting with the typed text."),
		},
		Accessibility: []string{
			"The tree has role tree, items role treeitem and nested lists role group; one item at a time is in the tab order.",
			"aria-level, aria-setsize and aria-posinset are rendered on the server, and branches report aria-expanded.",
			"Selected items carry aria-selected; with checkboxes, items carry aria-checked instead, with mixed on branches where only some items inside are checked.",
		},
	})
}

func basicTreeView() IsComponent {
	return TreeView("project",
		TreeViewItem("app", "app",
			TreeViewItem("app/main.go", "main.go"),
			TreeViewItem("app/routes.go", "routes.go"),
			TreeViewItem("app/views", "views",
				TreeViewItem("app/views/home.go", "home.go"),
				TreeViewItem("app/views/about.go", "about.go"),
			),
		),
		TreeViewItem("static", "static",
			TreeViewItem("static/logo.svg", "logo.svg"),
		),
		TreeViewItem("go.mod", "go.mod"),
	).Label("Project files").DefaultExpanded("app").DefaultValue("app/routes.go")
}

func multipleTreeView() IsComponent {
	return TreeView("inbox",
		TreeViewItem("work", "Work",
			TreeViewItem("work/reports", "Reports"),
			TreeViewItem("work/invoices", "Invoices"),
		),
		TreeViewItem("personal", "Personal",
			TreeViewItem("personal/travel", "Travel"),
			TreeViewItem("personal/recipes", "Recipes"),
		),
	).Label("Folders").Multiple().ExpandAll().DefaultValue("work/reports", "personal/travel")
}

func checkboxTreeView() IsComponent {
	return TreeView("permissions",
		TreeViewItem("articles", "Articles",
			TreeViewItem("articles.read", "Read"),
			TreeViewItem("articles.write", "Write"),
			TreeViewItem("articles.publish", "Publish"),
		),
		TreeViewItem("users", "Users",
			TreeViewItem("users.read", "Read"),
			TreeViewItem("users.delete", "Delete").Disabled(),
		),
	).Label("Permissions").Checkboxes().ExpandAll().DefaultChecked("articles.read", "articles.write", "users")
}

func treeViewVariants() IsComponent {
	return Div(
		smallTree("subtle").VariantSubtle(),
		smallTree("solid").VariantSolid(),
	).Element().Style(CssGrid(), GridCols(2), Gap(6))
}

func treeViewSizes() IsComponent {
	return Div(
		smallTree("extra-small").SizeExtraSmall(),
		smallTree("small").SizeSmall(),
		smallTree("medium").SizeMedium(),
	).Element().Style(CssGrid(), GridCols(3), Gap(6))
}

// smallTree is the tree the examples above restyle; name keeps each one's
// ids apart.
func smallTree(name string) *TreeViewRootComponent {
	return TreeView("tree-"+name,
		TreeViewItem("docs", "docs",
			TreeViewItem("docs/guide.md", "guide.md"),
			TreeViewItem("docs/faq.md", "faq.md"),
		),
		TreeViewItem("readme.md", "readme.md"),
	).Label(name).ExpandAll().DefaultValue("docs/guide.md")
}
