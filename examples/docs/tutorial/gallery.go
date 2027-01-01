package tutorial

func init() {
	Register(DocumentationPage{
		Section: Tutorials,
		Order:   14,
		Slug:    "gallery",
		Title:   "Build a photo gallery",
		Summary: "Image files served with the pages, a carousel, a responsive grid of cards and a lightbox dialog.",
		Icon:    func() IsComponent { return LuImages() },
		Content: galleryTutorial,
	})
}

func galleryTutorial() IsComponent {
	return Content(
		Headline("Build a photo gallery"),
		Lead("Wayfarer Prints sells travel posters. Its page opens with a carousel of favourites, then shows every poster in a grid of cards that fits any screen, and opens each one large in a lightbox. The posters are image files that the program carries inside it."),
		Paragraph("The finished code is the module examples/tutorials/gallery, a library package at the module root and a program in cmd/gallery, like the blog tutorial. Every part of the page is a component from the catalogue."),
		CodeListing(SourceFile(GallerySource, "doc.go")),

		Subheading("1. Files beside the code"),
		Paragraph("The posters live in a public folder in the module. Each is a small SVG drawing, so the tutorial stays light; photographs in JPEG or WebP work the same way."),
		CodeFile("public/posters/harbour.svg", SourceFile(GallerySource, "public/posters/harbour.svg")),
		Paragraph("The embed directive copies the folder into the program when it is built. The program is then the whole site: it can be copied to a server alone, with no folder to keep beside it."),
		CodeListing(SourceFile(GallerySource, "public_files.go")),

		Subheading("2. Describe a poster"),
		Paragraph("A poster is plain data. Its Description is what screen readers say in place of the picture, and what the browser shows if the file cannot load, so it says what the poster shows rather than what it is called."),
		CodeListing(SourceExcerpt(GallerySource, "poster.go", "Poster")),
		Paragraph("Every poster is drawn at the same size. Picture gives Image the address of the file, the description as its alternative text, and the size, so the browser keeps the picture's place while it loads and nothing below it jumps."),
		CodeListing(SourceExcerpt(GallerySource, "poster.go", "posterWidth")),
		CodeListing(SourceExcerpt(GallerySource, "poster.go", "Poster.Address")),
		CodeListing(SourceExcerpt(GallerySource, "poster.go", "Poster.Picture")),
		CodeListing(SourceExcerpt(GallerySource, "posters.go", "posters")),

		Subheading("3. A frame for the shop"),
		Paragraph("The layout is a Container, sized large, around a Stack of the shop's name, the page and a footer."),
		CodeListing(SourceExcerpt(GallerySource, "layout.go", "layout")),

		Subheading("4. A carousel of favourites"),
		Paragraph("Carousel shows its items one at a time, in a row that scrolls and snaps. It draws the previous and next buttons and a dot for each slide, and announces each slide to screen readers as one of so many; Label names the whole carousel."),
		CodeListing(SourceExcerpt(GallerySource, "favourites.go", "favouritesCarousel")),
		Paragraph("Each slide is a SimpleGrid of two columns: the poster, and a Stack with a badge, the title and the place."),
		CodeListing(SourceExcerpt(GallerySource, "favourites.go", "favouriteSlide")),

		Subheading("5. A grid of cards"),
		Paragraph("Each poster is a Card: the picture, a header with the title and place, and a footer with the price and a button. A Stack in a row puts the two ends of the footer apart."),
		CodeListing(SourceExcerpt(GallerySource, "poster_card.go", "PosterCard")),
		Paragraph("SimpleGrid with MinChildWidth makes as many columns as fit, each at least 16rem wide. The grid is one column on a phone and three on a wide screen, and no breakpoint is named."),
		CodeListing(SourceExcerpt(GallerySource, "poster_card.go", "posterGrid")),

		Subheading("6. A lightbox"),
		Paragraph("The lightbox is a Dialog, the browser's own dialog element. While it is open the rest of the page cannot be reached, Escape closes it, and focus returns to the button that opened it. The identifier ties each button to its dialog, so every poster has its own."),
		CodeListing(SourceExcerpt(GallerySource, "lightbox.go", "lightbox")),

		Subheading("7. Serve the files"),
		Paragraph("The page puts the carousel above the grid."),
		CodeListing(SourceExcerpt(GallerySource, "home.go", "home")),
		Paragraph("Assets serves every file of the embedded folder at its path: public/posters/harbour.svg at /public/posters/harbour.svg, which is the address Poster.Address writes. A page at the same path would win over a file."),
		CodeListing(SourceExcerpt(GallerySource, "routes.go", "Routes")),

		Subheading("8. Run it"),
		CodeListing(SourceFile(GallerySource, "cmd/gallery/main.go")),
		CodeListing(galleryRunCommands),
		Paragraph("The static build copies the posters into dist beside the page, so the shop works on any static host."),
	)
}
