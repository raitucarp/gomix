// Package breadcrumb renders a breadcrumb: the trail of links from the
// home page down to the current page. It is Chakra UI's Breadcrumb and
// Open UI's breadcrumb.
//
// It is plain HTML, a navigation landmark holding an ordered list, with no
// script. The separators between the links are drawn by the component and
// hidden from assistive technology; the current page is marked with
// aria-current.
//
//	Breadcrumb(
//		BreadcrumbLink("/", Text("Home")),
//		BreadcrumbLink("/docs", Text("Docs")),
//		BreadcrumbCurrentLink(Text("Breadcrumb")),
//	).VariantUnderlined()
package breadcrumb

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
