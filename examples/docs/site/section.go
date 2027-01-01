package site

// SiteSection is a part of the site, with its own place in the navigation.
// A section is compared by its words' address, so sections stay
// comparable, and map keys, although phrases are not.
type SiteSection struct {
	*sectionWords
	Path LocationPath
}

// sectionWords are what the site says of a section, in the page's
// language.
type sectionWords struct {
	Title LanguagePhrase
	// Summary says what the section holds, on its gallery card.
	Summary LanguagePhrase
	// Tagline says it in a few words, under its title in the navigation.
	Tagline LanguagePhrase
}

// The site's sections, in navigation order.
var (
	GettingStarted = SiteSection{&sectionWords{Title: SiteMessages.StartTitle(), Summary: SiteMessages.StartSummary(), Tagline: SiteMessages.StartTagline()}, "/start/"}
	Guides         = SiteSection{&sectionWords{Title: SiteMessages.GuidesTitle(), Summary: SiteMessages.GuidesSummary(), Tagline: SiteMessages.GuidesTagline()}, "/guides/"}
	Tutorials      = SiteSection{&sectionWords{Title: SiteMessages.TutorialsTitle(), Summary: SiteMessages.TutorialsSummary(), Tagline: SiteMessages.TutorialsTagline()}, "/tutorials/"}
	Elements       = SiteSection{&sectionWords{Title: SiteMessages.ElementsTitle(), Summary: SiteMessages.ElementsSummary(), Tagline: SiteMessages.ElementsTagline()}, "/elements/"}
	Styles         = SiteSection{&sectionWords{Title: SiteMessages.StylesTitle(), Summary: SiteMessages.StylesSummary(), Tagline: SiteMessages.StylesTagline()}, "/styles/"}
	Components     = SiteSection{&sectionWords{Title: SiteMessages.ComponentsTitle(), Summary: SiteMessages.ComponentsSummary(), Tagline: SiteMessages.ComponentsTagline()}, "/components/"}
	Templates      = SiteSection{&sectionWords{Title: SiteMessages.TemplatesTitle(), Summary: SiteMessages.TemplatesSummary(), Tagline: SiteMessages.TemplatesTagline()}, "/templates/"}
	Icons          = SiteSection{&sectionWords{Title: SiteMessages.IconsTitle(), Summary: SiteMessages.IconsSummary(), Tagline: SiteMessages.IconsTagline()}, "/icons/"}
	Addons         = SiteSection{&sectionWords{Title: SiteMessages.AddonsTitle(), Summary: SiteMessages.AddonsSummary(), Tagline: SiteMessages.AddonsTagline()}, "/addons/"}
	Reference      = SiteSection{&sectionWords{Title: SiteMessages.ReferenceTitle(), Summary: SiteMessages.ReferenceSummary(), Tagline: SiteMessages.ReferenceTagline()}, "/reference/"}
)

var sections = []SiteSection{GettingStarted, Guides, Tutorials, Elements, Styles, Components, Templates, Icons, Addons, Reference}
