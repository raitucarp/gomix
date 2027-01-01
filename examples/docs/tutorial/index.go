package tutorial

func init() {
	Register(DocumentationPage{
		Section: Tutorials,
		Order:   0,
		Slug:    "",
		Title:   "Tutorials",
		Summary: "Build complete apps step by step.",
		Content: tutorials,
	})
}

func tutorials() IsComponent {
	return Content(
		Headline("Tutorials"),
		Lead("Step-by-step builds of complete apps, from a single page to a site with accounts. Each is a runnable module in the repository under examples/tutorials, and every step quotes its code exactly."),

		Subheading("Beginner"),
		Paragraph("Pages, layouts, styles and forms that the server reads."),
		Gallery(
			tutorialCard("Build a landing page", "/tutorials/landing/", "A hero, a feature grid with icons, pricing and questions, for every screen size."),
			tutorialCard("Build a blog", "/tutorials/blog/", "Pages, a shared layout, a route per post and a static build."),
			tutorialCard("Theme an app", "/tutorials/theming/", "The Open Props preset, a palette of your own, a recipe for buttons, and dark mode."),
			tutorialCard("Build a poll", "/tutorials/poll/", "A native form that posts to the server, a cookie so each browser votes once, and results as bars."),
			tutorialCard("Build a photo gallery", "/tutorials/gallery/", "Image files served with the pages, a carousel, a responsive grid of cards and a lightbox dialog."),
			tutorialCard("Build a URL shortener", "/tutorials/shortener/", "A form checked on the server, a typed route that redirects, and a link to copy or scan."),
			tutorialCard("Build a quiz", "/tutorials/quiz/", "One question per page, the answers carried in a typed address, steps, and a score at the end."),
			tutorialCard("Build a guestbook", "/tutorials/guestbook/", "A form that htmx sends, errors beside each field and an out-of-band swap that adds the entry."),
		),

		Subheading("Intermediate"),
		Paragraph("Parts of the page that change without reloading it, with htmx or state."),
		Gallery(
			tutorialCard("Build a dashboard", "/tutorials/dashboard/", "A grid layout, stat cards, a table, a form, an accordion and an htmx fragment."),
			tutorialCard("Build a todo list", "/tutorials/todo/", "Add, tick off and delete tasks: a typed route per task, PATCH and DELETE, and small answers."),
			tutorialCard("Build a shop cart", "/tutorials/shop/", "A basket kept in the browser with the state addon, a total that follows every change, and an order the server prices."),
			tutorialCard("Build an expense tracker", "/tutorials/expenses/", "Money in cents, a checked form, and a month summed on the server into statistics and charts."),
			tutorialCard("Build a contacts app", "/tutorials/contacts/", "Search as you type, pages of plain links, a dialog that adds a contact, and toasts."),
			tutorialCard("Build a chat", "/tutorials/chat/", "A support chat: htmx sends each message, and the answer is written word by word."),
			tutorialCard("Build a multilingual site", "/tutorials/multilingual/", "A café in three languages: typed messages, plurals, numbers in each language's style, and a language switcher."),
		),

		Subheading("Advanced"),
		Paragraph("Apps that hold up under many users at once: shared state kept safe, redirects, and pages that update themselves."),
		Gallery(
			tutorialCard("Build an event booking site", "/tutorials/booking/", "Seats that count down live, a box office that never oversells, a redirect after booking, and a ticket."),
			tutorialCard("Build and deploy a documentation site", "/tutorials/docs-site/", "Markdown files, a sidebar and a pager, a static build, and a GitHub Pages workflow."),
			tutorialCard("Build a microblog", "/tutorials/microblog/", "Accounts and sessions, posts and likes through htmx, follows, and a timeline that loads as you read."),
		),
	)
}

// tutorialCard is a tutorial's card: its picture, its title and what it
// covers, linking to it.
func tutorialCard(title string, address LocationPath, covers string) IsComponent {
	return SectionGalleryCard(Tutorials, title, covers, address)
}
