package designsystem

func rolesAndModesPage() IsComponent {
	return Content(
		Headline("Roles and modes"),
		Lead("Components never name a colour. They name a role: the page's surface, a card's surface, ink for text, soft ink, an edge for borders, the halo of focus. DesignRole sets the colour a role plays, in light mode and in dark mode, so every component follows."),
		Example("Harbour's surface, card, ink and edge", roleCard),
		DataTable(
			[]string{"Value", "Light mode", "Dark mode"},
			[]string{"DesignFromScale(\"sand\", 25)", "step 25 of sand", "step 25 of sand's dark steps"},
			[]string{"DesignLightDark(\"#ffffff\", \"#10191c\")", "the first colour", "the second colour"},
			[]string{"DesignColor(\"#000000\")", "the colour", "the same colour"},
		),
		Paragraph("Each role is a token of the components package: TokenSurface, TokenSurfaceSoft, TokenSurfaceCard, TokenInk, TokenInkSoft, TokenInkFaint, TokenEdge, TokenEdgeStrong, TokenHalo and the status roles such as TokenSurfaceError and TokenInkSuccess. Roles you leave keep gomix's colours."),

		Subheading("Default palette"),
		Paragraph("DesignDefaultPalette picks the palette components use where no element picks one. Harbour's is tide, so a plain button is tide blue inside it."),
		Example("Buttons with no palette of their own", defaultPalette),

		Subheading("Dark mode"),
		Paragraph("Every role has its dark value, and every scale its dark steps, so dark mode needs nothing more: it follows the reader's system setting, or the colour scheme the page picks with data-color-scheme on its root. Switch this site's colour scheme in its header and every Harbour example on these pages turns dark with it."),

		Subheading("Modes"),
		Paragraph("A mode is a set of settings and roles that apply inside an element that turns it on, as Figma's variable modes do. DesignMode names one; DesignSetMode turns modes on for an element and everything in it, several at once. Harbour's compact mode shrinks the spacing unit, so every gap and padding shrinks with it; its contrast mode makes ink and edges black, or white in the dark."),
		CodeFile("timetable.go", applySnippet),
		Example("Harbour's compact and contrast modes", modes),
		RelatedLinks(
			RelatedLink{Title: "Palettes in components", Path: "/components/"},
			RelatedLink{Title: "Dark mode variants", Path: "/styles/variants"},
		),
	)
}
