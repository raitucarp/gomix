package dashboard

// layout puts every page beside the dashboard's sidebar, which is hidden
// on small screens.
func layout() IsComponent {
	menu := Ul().Element().Style(menuStyle...)
	for _, entry := range []string{"Overview", "Orders", "Customers", "Settings"} {
		menu.Children(Li(A(Text(entry)).Href("/").Element().Style(menuLinkStyle...)))
	}
	page := Div(
		Aside(
			P(Text("Northwind")).Element().Style(brandStyle...),
			Nav(menu),
		).Element().Style(sidebarStyle...),
		Main(Slot().Element()).Element().Style(mainStyle...),
	).Element().Style(pageStyle...)
	SetPalette(page, PaletteTeal)
	return page
}
