package addon

func init() {
	Register(DocumentationPage{
		Section: Addons,
		Order:   12,
		Slug:    "motion",
		Title:   "Motion",
		Summary: "Entrances, hover effects, ambient movement, backdrops and gradient text, in CSS.",
		Icon:    AddonIcon("motion"),
		Content: motionPage,
	})
}

func motionPage() IsComponent {
	return Content(
		Headline("Motion"),
		Lead("The motion addon brings a page to life with CSS animation: entrances as elements scroll into view, hover effects, gentle ambient movement, colourful backdrops and gradient text."),
		Subheading("Install"),
		Paragraph("MotionAddon adds a small script to every page and writes the motion stylesheet only on the pages that use an effect. Motion wraps a component; its methods choose the effects."),
		CodeListing(motionInstallSnippet),
		Note("Without the script, or when the reader asks for reduced motion, every element shows at once and keeps still."),

		Subheading("Entrances"),
		Paragraph("An entrance plays once, when the element scrolls into view. Repeat plays it each time the element comes back: the tiles below repeat, so scroll away and back to see them again."),
		Example("Every entrance", motionEntrances),
		Paragraph("Stagger plays the entrance on each child in turn instead of the element itself, the given milliseconds apart: a list or a grid that fills in. Duration sets how long an entrance plays, 700 milliseconds unless set, and Delay waits before it starts."),
		Example("A grid that fills in", motionStagger),
		Example("A slow entrance after a pause", motionTiming),

		Subheading("Hover"),
		Paragraph("A hover effect plays while the pointer rests on the element, or while it has keyboard focus."),
		Example("Hover effects", motionHovers),

		Subheading("Ambient movement"),
		Paragraph("An ambient movement repeats for as long as the element shows. Keep it for one small thing on a page, such as a logo or a badge."),
		Example("Ambient movements", motionAmbient),

		Subheading("Backdrops"),
		Paragraph("A backdrop paints a background behind the element's content. Aurora drifts soft glows, Mesh is a still wash, Spotlight lights the spot under the pointer, and Dots and Grid are fine patterns."),
		Example("Backdrops", motionBackdrops),

		Subheading("Gradient text"),
		Paragraph("TextGradient paints text with a still gradient of the blend's hues; TextShimmer makes the gradient flow along it."),
		Example("Gradient text", motionText),

		Subheading("Blends"),
		Paragraph("Backdrops and gradient text are painted with a blend of three hues, which applies to the element and everything inside it. BlendGo is the default; BlendLagoon, BlendOcean, BlendSunset, BlendForest and BlendBerry are the others, each in light and dark mode. This site sets BlendLagoon on its frame, so every page inherits it."),
		Example("Three blends", motionBlends),
	)
}
