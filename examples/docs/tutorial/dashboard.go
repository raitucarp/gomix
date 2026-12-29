package tutorial

func init() {
	Register(DocumentationPage{
		Section: Tutorials,
		Order:   2,
		Slug:    "dashboard",
		Title:   "Build a dashboard",
		Summary: "A grid layout, stat cards, a table, a form, an accordion and an htmx fragment.",
		Content: dashboardTutorial,
	})
}

func dashboardTutorial() IsComponent {
	return Content(
		Headline("Build a dashboard"),
		Lead("Northwind is the overview page of a small shop's admin: three figures at the top, then the latest orders, recent activity that refreshes from the server, a form to invite a colleague, and answers to common questions."),
		Paragraph("The finished code is the module examples/tutorials/dashboard. It is set up like the blog tutorial: a library package at the module root and a program in cmd/dashboard. Its doc.go also includes the htmx addon, so HtmxAddon and Htmx are among the aliases."),
		CodeSample(SourceFile(DashboardSource, "doc.go")),

		Subheading("1. The data"),
		Paragraph("The figures and orders are plain Go values. OrderStatus is a named string with a constant for each status, so a typo is a compile error rather than a blank badge."),
		CodeSample(SourceExcerpt(DashboardSource, "data.go", "Stat")),
		CodeSample(SourceExcerpt(DashboardSource, "data.go", "OrderStatus")),

		Subheading("2. Sidebar and grid"),
		Paragraph("The layout puts a sidebar beside the page. The sidebar is Hidden on small screens and shown as a Block from the Md breakpoint up. SetPalette on the outermost element chooses teal for every palette token inside it."),
		CodeSample(SourceExcerpt(DashboardSource, "layout.go", "layout")),
		Paragraph("The styles live together in style.go. The grids are one column by default and gain columns at a breakpoint: GridCols(3) inside Md for the stat cards, GridCols(2) inside Lg for the panels."),
		CodeSample(SourceExcerpt(DashboardSource, "style.go", "pageStyle")),

		Subheading("3. Stat cards"),
		Paragraph("A stat card shows a figure and its change, coloured with TokenFgSuccess or TokenFgError depending on whether the change is good news."),
		CodeSample(SourceExcerpt(DashboardSource, "stat_card.go", "StatCard")),
		preview(DashboardStatCard(DashboardStat{Label: "Revenue", Value: "€18,240", Change: "+12% from last week", Rising: true})),

		Subheading("4. A table of orders"),
		Paragraph("The table is built from Table, THead, TBody, Tr, Th and Td. Each status badge takes its colours from palette tokens, and SetPalette on the badge picks the palette, so one badge style serves green, blue and orange."),
		CodeSample(SourceExcerpt(DashboardSource, "orders_table.go", "ordersTable")),
		CodeSample(SourceExcerpt(DashboardSource, "orders_table.go", "statusBadge")),

		Subheading("5. A native form"),
		Paragraph("The invitation form is plain HTML: an email input the browser validates, a select for the role, and a submit button. No script is involved."),
		CodeSample(SourceExcerpt(DashboardSource, "invite_form.go", "inviteForm")),

		Subheading("6. Help in an accordion"),
		Paragraph("The help topics are an accordion. Each item has a trigger and content; only one item is open at a time unless you call Multiple. The accordion's keyboard behaviour comes from Use, which the routes add to the page."),
		CodeSample(SourceExcerpt(DashboardSource, "help.go", "helpTopics")),

		Subheading("7. Refresh a panel with htmx"),
		Paragraph("The activity panel has a Refresh button. Htmx gives the button an hx-get to the fragment's address and an hx-target, the list's container; when it is clicked, htmx asks the server for the fragment and swaps it in, without reloading the page."),
		CodeSample(SourceExcerpt(DashboardSource, "activity.go", "activityPanel")),
		CodeSample(SourceExcerpt(DashboardSource, "activity.go", "activityFragment")),
		Paragraph("A fragment is sent on its own, without the page around it, so it carries no utility styles: those are collected into the CSS of a whole page. The list is therefore styled by a recipe, whose classes sit on the elements themselves and whose CSS is already in the page that first showed the list."),
		CodeSample(SourceFile(DashboardSource, "activity_recipe.go")),
		CodeSample(SourceExcerpt(DashboardSource, "activity.go", "activityList")),

		Subheading("8. Put the page together"),
		Paragraph("The overview places the stat cards above a grid of panels, each under a title."),
		CodeSample(SourceExcerpt(DashboardSource, "overview.go", "overview")),
		Paragraph("Routes adds the layout, the browser side of the components and htmx, the page, and the fragment with FragmentAt."),
		CodeSample(SourceExcerpt(DashboardSource, "routes.go", "Routes")),

		Subheading("9. Run it"),
		CodeSample(SourceFile(DashboardSource, "cmd/dashboard/main.go")),
		CodeSample(dashboardRunCommands),
		Paragraph("Fragments answer only requests from htmx, which send the HX-Request header; any other request gets a 404. To see the fragment by hand while the server runs:"),
		CodeSample(fragmentRequest),
		Paragraph("A static build writes the overview page but not the fragment, because fragments need a server; the Refresh button works only when the dashboard is served."),
	)
}
