package site

// sectionGroup is a heading of the site's navigation and the sections
// under it. A group of one section is a plain link to it.
type sectionGroup struct {
	// Name tells the group apart in the page, whatever its title reads.
	Name     string
	Title    LanguagePhrase
	Sections []SiteSection
}

// The groups of the navigation: what teaches, what a page is built from,
// and what to look up. Together they hold every section once, in
// navigation order.
var (
	learnGroup       = sectionGroup{Name: "learn", Title: SiteMessages.Learn(), Sections: []SiteSection{GettingStarted, Guides, Tutorials}}
	buildGroup       = sectionGroup{Name: "build", Title: SiteMessages.Build(), Sections: []SiteSection{Elements, Styles, Components, Templates, Icons, Addons}}
	lookUpGroup      = sectionGroup{Name: "reference", Title: SiteMessages.ReferenceTitle(), Sections: []SiteSection{Reference}}
	navigationGroups = []sectionGroup{learnGroup, buildGroup, lookUpGroup}
)

// holds reports whether the group has the section.
func (group sectionGroup) holds(section SiteSection) bool {
	for _, held := range group.Sections {
		if held == section {
			return true
		}
	}
	return false
}

// addresses are the paths of the group's sections.
func (group sectionGroup) addresses() []string {
	addresses := make([]string, len(group.Sections))
	for index, section := range group.Sections {
		addresses[index] = string(section.Path)
	}
	return addresses
}
