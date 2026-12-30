package markup

func init() {
	Register(DocumentationPage{
		Section: Elements,
		Order:   7,
		Slug:    "media",
		Title:   "Media",
		Summary: "Images, pictures, video, audio, embedded pages and canvases.",
		Content: mediaPage,
	})
}

func mediaPage() IsComponent {
	return Content(
		Headline("Media"),
		Lead("Media elements show images, play sound and video, and embed other documents."),
		Paragraph("Img shows an image; give it Alt, and Width and Height so the page does not move while it loads. Picture offers the browser alternatives through Source elements, by media query or format. Video and Audio play media, with Track for captions. Iframe embeds a page; SrcDoc embeds an element tree as that page. Canvas is a surface for scripts to draw on, Map and Area turn regions of an image into links, and Object embeds other content."),
		Paragraph("A static build copies no image files, so the examples below carry their drawings in the address itself: each is an .svg file of this guide, embedded and turned into a data address."),
		Example("Images and figures", imagesAndFigures),
		Example("Video and an embedded document", videoAndFrame),
		Note("Known gap: Img takes one child, which an img cannot have and the constructor ignores; pass nil."),
		RelatedLinks(
			RelatedLink{Title: "Every element, with its attribute methods", Path: "/elements/every-element"},
			RelatedLink{Title: "How elements work", Path: "/elements/"},
		),
	)
}
