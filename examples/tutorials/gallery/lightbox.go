package gallery

// lightbox opens the poster large in a dialog. Dialog is the browser's own
// dialog element: it keeps focus inside while open, closes on Escape, and
// gives focus back to the button that opened it. The identifier ties the
// button to its dialog, so each poster has its own.
func lightbox(poster Poster) IsComponent {
	return Dialog("lightbox-"+poster.Slug,
		DialogTrigger(Text("View larger")),
		DialogBackdrop(),
		DialogContent(
			DialogHeader(
				DialogTitle(Text(poster.Title)),
				DialogDescription(Text(poster.Place)),
			),
			DialogBody(Center(poster.Picture().ShapeRounded())),
			DialogCloseTrigger(),
		),
	).SizeLarge()
}
