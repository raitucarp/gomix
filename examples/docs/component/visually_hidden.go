package component

func init() {
	Register(ComponentPage{
		Name:        "VisuallyHidden",
		Summary:     "Content hidden from sight but still read by screen readers, such as labels for icon buttons.",
		AlsoKnownAs: []string{"Screen reader only", "sr-only"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicVisuallyHidden),
			Demonstrate("Hiding an element itself", visuallyHiddenOf),
			Demonstrate("Shown on focus", focusableVisuallyHidden),
		},
		Parts: []AnatomyPart{
			Anatomy("VisuallyHidden", "span", "Clipped to a single pixel, out of the layout, but in the accessibility tree."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Tab", "Focuses a focusable hidden element, which then shows."),
		},
		Accessibility: []string{
			"Unlike display none, visually hidden content is announced by screen readers and found by find in page.",
			"Focusable content inside it stays reachable; use Focusable so it shows while focused.",
		},
	})
}

func basicVisuallyHidden() IsComponent {
	return Box(
		Text("3 new messages"),
		VisuallyHidden(Text(", in your inbox")),
	)
}

func visuallyHiddenOf() IsComponent {
	return StyledText(
		VisuallyHiddenOf(NativeCheckbox()),
		CheckboxIndicator(),
		Text("The native checkbox is hidden, the checkbox indicator draws it."),
	).AsLabel().Component().InlineFlex().ItemsCenter().Gap(2).CursorPointer()
}

func focusableVisuallyHidden() IsComponent {
	return Stack(
		Text("Press Tab inside this example."),
		VisuallyHidden(Link(Text("Jump to the footer")).Href("#footer")).Focusable(),
	).Gap(2)
}
