package component

func init() {
	Register(ComponentPage{
		Name:        "EmptyState",
		Summary:     "What a page or list shows when it has nothing to show yet, and what to do about it.",
		AlsoKnownAs: []string{"Blank slate", "Zero state"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicEmptyState),
			Demonstrate("With actions", emptyStateWithActions),
			Demonstrate("Sizes", emptyStateSizes),
		},
		Parts: []AnatomyPart{
			Anatomy("EmptyState", "div", "Fills the space the missing content would take."),
			Anatomy("EmptyStateIndicator", "div", "An icon that pictures what is missing."),
			Anatomy("EmptyStateTitle", "h3", "Says what is missing."),
			Anatomy("EmptyStateDescription", "p", "Explains why, and what to do."),
			Anatomy("EmptyStateActions", "div", "Buttons or links that fill the space."),
		},
		Accessibility: []string{
			"The title is a heading, so the empty state is found by heading navigation; the icon is hidden from assistive technology.",
		},
	})
}

func basicEmptyState() IsComponent {
	return EmptyState(
		EmptyStateIndicator(RenderGlyph(GlyphSearch)),
		EmptyStateTitle(Text("No results found")),
		EmptyStateDescription(Text("Try another word, or fewer filters.")),
	)
}

func emptyStateWithActions() IsComponent {
	return EmptyState(
		EmptyStateIndicator(RenderGlyph(GlyphUpload)),
		EmptyStateTitle(Text("No files yet")),
		EmptyStateDescription(Text("Upload a file to share it with your team.")),
		EmptyStateActions(
			Button(Text("Upload a file")).StartIcon(RenderGlyph(GlyphUpload)),
			Button(Text("Learn more")).VariantOutline(),
		),
	)
}

func emptyStateSizes() IsComponent {
	return Stack(
		InboxEmptyState().SizeSmall(),
		InboxEmptyState().SizeMedium(),
		InboxEmptyState().SizeLarge(),
	).Gap(4)
}

// InboxEmptyState is the empty inbox the size example shows in each size.
func InboxEmptyState() *EmptyStateRootComponent {
	return EmptyState(
		EmptyStateIndicator(RenderGlyph(GlyphCheck)),
		EmptyStateTitle(Text("You are all caught up")),
		EmptyStateDescription(Text("New messages will show here.")),
	)
}
