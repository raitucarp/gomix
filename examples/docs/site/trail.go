package site

// trail shows where the page sits: its section, its group and itself.
func trail(current DocumentationPage) IsComponent {
	items := []*BreadcrumbItemComponent{BreadcrumbItem(BreadcrumbLink(string(current.Section.Path), Translation(current.Section.Title)))}
	if current.Group != nil {
		items = append(items, BreadcrumbItem(Translation(current.Group.Title)))
	}
	if current.Slug != "" {
		items = append(items, BreadcrumbItem(BreadcrumbCurrentLink(Text(current.Title))))
	}
	return Breadcrumb(items...).LabelTranslation(SiteMessages.YouAreHere()).SizeSm().Element().Style(trailStyle...)
}

var trailStyle = []ApplyProp{Mb(4)}
