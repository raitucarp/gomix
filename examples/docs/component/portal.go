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
		Playground: Play(playedPortal, portalFrame),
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
			Show(false, PortalToast("Rendered at the end of the page body.")).Bind("toast"),
		),
	)
}

func portalContainer() IsComponent {
	return Stack(
		Stack(Text("The container:")).Gap(2).Component().Id("portal-target").Px(3).Py(3).Border().RoundedMd(),
		Text("Written here, rendered above."),
		Portal(StyledText(Text("Moved into the container.")).AsStrong()).Container("#portal-target"),
	).Gap(3)
}

func portalOutOfClipping() IsComponent {
	return ShowScope("note", false,
		Box(
			ShowToggle("note", Text("Open a note from this clipping box")),
			Portal(
				Show(false, PortalToast("Not clipped: this note is in the body.")).Bind("note"),
			),
		).Style(OverflowHidden(), H(12), Px(3), Py(3), Border(), RoundedMd()),
	)
}

func disabledPortal() IsComponent {
	return Portal(Text("Rendered where it is written.")).Disabled()
}

// PortalToast is a note pinned to the corner of the window.
func PortalToast(message string) *BoxRootComponent {
	return Box(Text(message)).
		Style(Fixed(), Bottom(4), End(4), Z(50), Px(4), Py(2), RoundedMd(), ShadowLg(), BgColor(TokenSurfaceInverse), TextColor(TokenInkInverse))
}

// playedPortal is the toast the playground renders elsewhere.
func playedPortal() *PortalRootComponent {
	return Portal(
		Show(false, PortalToast("Rendered at the end of the page body.")).Bind("toast"),
	)
}

// portalFrame is the switch that shows the toast.
func portalFrame(portal *PortalRootComponent) IsComponent {
	return ShowScope("toast", false,
		ShowToggle("toast", Text("Show a toast")),
		portal,
	)
}
