package component

func init() {
	Register(ComponentPage{
		Name:        "Portal",
		Summary:     "Content written in one place and rendered elsewhere in the page, such as at the end of the body, out of clipping and stacking contexts.",
		AlsoKnownAs: []string{"Teleport", "Layer"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicPortal),
			Demonstrate("Into a container", portalContainer),
			Demonstrate("Out of a clipping box", portalOutOfClipping),
			Demonstrate("Disabled", disabledPortal),
		},
		Parts: []AnatomyPart{
			Anatomy("Portal", "div", "Stays where it is written, giving the content its Alpine scope."),
			Anatomy("Template", "template", "Holds the content; Alpine's x-teleport renders it into the container."),
			Anatomy("Content", "div", "The content, rendered at the end of the container."),
		},
		Accessibility: []string{
			"Moved content leaves the reading order of the place it is written; use portals for overlays that manage focus, such as dialogs and toasts.",
			"Without JavaScript the template is never rendered; keep content that must always be seen out of portals, or Disable them.",
		},
	})
}

func basicPortal() IsComponent {
	return ShowScope("toast", false,
		ShowToggle("toast", Text("Show a toast")),
		Portal(
			Show(false, portalToast("Rendered at the end of the page body.")).Bind("toast"),
		),
	)
}

func portalContainer() IsComponent {
	return Div(
		Div(Text("The container:")).Element().Id("portal-target").Style(CssGrid(), Gap(2), Px(3), Py(3), Border(), RoundedMd()),
		Text("Written here, rendered above."),
		Portal(Strong(Text("Moved into the container."))).Container("#portal-target"),
	).Element().Style(CssGrid(), Gap(3))
}

func portalOutOfClipping() IsComponent {
	return ShowScope("note", false,
		Div(
			ShowToggle("note", Text("Open a note from this clipping box")),
			Portal(
				Show(false, portalToast("Not clipped: this note is in the body.")).Bind("note"),
			),
		).Element().Style(OverflowHidden(), H(12), Px(3), Py(3), Border(), RoundedMd()),
	)
}

func disabledPortal() IsComponent {
	return Portal(Text("Rendered where it is written.")).Disabled()
}

// portalToast is a note pinned to the corner of the window.
func portalToast(message string) IsComponent {
	return Div(Text(message)).Element().
		Style(Fixed(), Bottom(4), End(4), Z(50), Px(4), Py(2), RoundedMd(), ShadowLg(), BgColor(TokenSurfaceInverse), TextColor(TokenInkInverse))
}
