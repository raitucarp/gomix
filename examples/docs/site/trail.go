package site

// trail shows where the page sits: its section, its group and itself.
func trail(current DocumentationPage) IsComponent {
	items := []*BreadcrumbItemComponent{BreadcrumbItem(BreadcrumbLink(string(current.Section.Path), Text(current.Section.Title)))}
	if current.Group != "" {
		items = append(items, BreadcrumbItem(Text(current.Group)))
	}
	if current.Slug != "" {
		items = append(items, BreadcrumbItem(BreadcrumbCurrentLink(Text(current.Title))))
	}
	return Breadcrumb(items...).Label("You are here").SizeSm().Element().Style(trailStyle...)
}

var trailStyle = []ApplyProp{Mb(4)}
