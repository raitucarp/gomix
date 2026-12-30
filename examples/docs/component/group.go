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
	return Group(GroupOutlinedButton("Save draft"), GroupOutlinedButton("Preview"), GroupOutlinedButton("Publish")).Label("Post actions")
}

func attachedGroup() IsComponent {
	return Group(GroupOutlinedButton("Day"), GroupOutlinedButton("Week"), GroupOutlinedButton("Month")).Attached().Label("Calendar view")
}

func growingGroup() IsComponent {
	return Group(GroupOutlinedButton("Monthly"), GroupOutlinedButton("Yearly")).Attached().Grow().Label("Billing period")
}

func verticalGroup() IsComponent {
	return Group(GroupOutlinedButton("Top"), GroupOutlinedButton("Middle"), GroupOutlinedButton("Bottom")).
		Attached().OrientationVertical().Label("Vertical alignment")
}

// GroupOutlinedButton is a small outlined button, for the group examples.
func GroupOutlinedButton(label string) IsComponent {
	return Button(Text(label)).VariantOutline().SizeSmall()
}
