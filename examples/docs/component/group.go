package component

func init() {
	Register(ComponentPage{
		Name:        "Group",
		Summary:     "Controls side by side as one unit; attached groups join them with shared borders.",
		AlsoKnownAs: []string{"Button group", "Input group"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicGroup),
			Demonstrate("Attached", attachedGroup),
			Demonstrate("Grow", growingGroup),
			Demonstrate("Vertical", verticalGroup),
		},
		Parts: []AnatomyPart{
			Anatomy("Group", "div", "Holds the controls; role=\"group\", named with Label."),
			Anatomy("item", "any", "Each child, which keeps its own element and parts."),
		},
		Accessibility: []string{
			"A group has role=\"group\"; name it with Label so screen readers announce what the controls are for.",
			"The controls keep their own roles and stay separate Tab stops. For one Tab stop with arrow keys, use Toolbar.",
		},
	})
}

func basicGroup() IsComponent {
	return Group(outlinedButton("Save draft"), outlinedButton("Preview"), outlinedButton("Publish")).Label("Post actions")
}

func attachedGroup() IsComponent {
	return Group(outlinedButton("Day"), outlinedButton("Week"), outlinedButton("Month")).Attached().Label("Calendar view")
}

func growingGroup() IsComponent {
	return Group(outlinedButton("Monthly"), outlinedButton("Yearly")).Attached().Grow().Label("Billing period")
}

func verticalGroup() IsComponent {
	return Group(outlinedButton("Top"), outlinedButton("Middle"), outlinedButton("Bottom")).
		Attached().OrientationVertical().Label("Vertical alignment")
}

// outlinedButton is a plain button with a border, for the group examples.
func outlinedButton(label string) IsComponent {
	return Button(Text(label)).Element().Style(
		Px(3), Py(2), TextSm(), Border(), BorderColor(TokenBorder), RoundedMd(), BgColor(TokenBg),
		Hover(BgColor(TokenBgMuted)),
	)
}
