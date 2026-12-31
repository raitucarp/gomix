package element

// MetaProperty names what a meta tag describes for the Open Graph
// protocol, which link previews in chat apps and social sites read.
type MetaProperty string

// The Open Graph properties of a page: what it is, where it lives and the
// picture a preview shows.
const (
	MetaPropertyTitle       MetaProperty = "og:title"
	MetaPropertyDescription MetaProperty = "og:description"
	MetaPropertyType        MetaProperty = "og:type"
	MetaPropertyAddress     MetaProperty = "og:url"
	MetaPropertySiteName    MetaProperty = "og:site_name"
	MetaPropertyLocale      MetaProperty = "og:locale"
	MetaPropertyImage       MetaProperty = "og:image"
	MetaPropertyImageWidth  MetaProperty = "og:image:width"
	MetaPropertyImageHeight MetaProperty = "og:image:height"
	MetaPropertyImageAlt    MetaProperty = "og:image:alt"
	// MetaPropertyModified is when an article last changed, for an
	// og:type of article.
	MetaPropertyModified MetaProperty = "article:modified_time"
)

// Property sets what the tag describes for the Open Graph protocol; its
// value goes in Content.
func (m *meta) Property(property MetaProperty) *meta {
	m.el.AddAttribute("property", string(property))
	return m
}

// The names of the tags X, formerly Twitter, reads for its cards; other
// apps read them too.
const (
	MetaNameTwitterCard        MetaName = "twitter:card"
	MetaNameTwitterTitle       MetaName = "twitter:title"
	MetaNameTwitterDescription MetaName = "twitter:description"
	MetaNameTwitterImage       MetaName = "twitter:image"
	MetaNameTwitterImageAlt    MetaName = "twitter:image:alt"
)
