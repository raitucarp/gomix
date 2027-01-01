package site

// DocumentationPage is one page of the site.
type DocumentationPage struct {
	Section SiteSection
	// Order places the page within its section; lower comes first.
	Order int
	// Slug is the page's path below its section; "" is the section's
	// first page.
	Slug  string
	Title string
	// ShortTitle names the page in its section's sidebar when the page's
	// group already says the rest of its title, as "button" under
	// Components says components/button. A page without one shows its
	// Title there.
	ShortTitle string
	Summary    string
	// Group gathers pages under a heading in the section's navigation,
	// such as a component's category; pages without one come first.
	Group *PageGroup
	// Icon draws the page beside its title in the sidebar; a page without
	// one shows its title alone.
	Icon    func() IsComponent
	Content func() IsComponent
	// Parameters are extra page parameters, such as a theme for this page
	// alone.
	Parameters []AppParam
	// SourceFile is the file that registers the page, such as
	// "addon/math.go", which its Code button shows. Register fills it in.
	SourceFile string
}

// sidebarLabel is the page's name in its section's sidebar: its short
// title, or its title.
func (page DocumentationPage) sidebarLabel() string {
	if page.ShortTitle != "" {
		return page.ShortTitle
	}
	return page.Title
}

// Path returns where the page is served.
func (page DocumentationPage) Path() LocationPath {
	return page.Section.Path + LocationPath(page.Slug)
}

func (page DocumentationPage) documentationPage() DocumentationPage { return page }
