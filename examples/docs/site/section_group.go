package site

// SectionGroup is a heading of the site's navigation and the sections
// under it. A group of one section is a plain link to it.
type SectionGroup struct {
	// Name tells the group apart in the page, whatever its title reads.
	Name     string
	Title    string
	Sections []SiteSection
}

// The groups of the navigation: what teaches, what a page is built from,
// and what to look up. Together they hold every section once, in
// navigation order.
var (
	Learn            = SectionGroup{Name: "learn", Title: "Learn", Sections: []SiteSection{GettingStarted, Guides, Tutorials}}
	Build            = SectionGroup{Name: "build", Title: "Build", Sections: []SiteSection{Elements, Styles, Components, Templates, Icons, Addons}}
	LookUp           = SectionGroup{Name: "reference", Title: "Reference", Sections: []SiteSection{Reference}}
	navigationGroups = []SectionGroup{Learn, Build, LookUp}
)

// holds reports whether the group has the section.
func (group SectionGroup) holds(section SiteSection) bool {
	for _, held := range group.Sections {
		if held == section {
			return true
		}
	}
	return false
}

// addresses are the paths of the group's sections.
func (group SectionGroup) addresses() []string {
	addresses := make([]string, len(group.Sections))
	for index, section := range group.Sections {
		addresses[index] = string(section.Path)
	}
	return addresses
}
