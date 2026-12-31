package designsystem

// pageGroup is the sidebar group of these pages, in the Styles section.
const pageGroup = "Design system"

func init() {
	for index, page := range []DocumentationPage{
		{Slug: "design-system", Title: "Design system", Summary: "Describe a whole design system in Go: colour scales, type, roles, modes and component looks, applied to an app or one element.", Content: overviewPage},
		{Slug: "colour-scales", Title: "Colour scales", Summary: "Twelve light and twelve dark steps worked out from one colour, in OKLCH, for palettes, roles and utilities.", Content: colourScalesPage},
		{Slug: "text-styles", Title: "Text styles and settings", Summary: "Named text styles with size, weight, line height, letter spacing and fonts, and every other theme setting.", Content: textStylesPage},
		{Slug: "roles-and-modes", Title: "Roles and modes", Summary: "The colour each role plays in light and dark mode, the default palette, and modes such as compact or high contrast.", Content: rolesAndModesPage},
		{Slug: "component-looks", Title: "Component looks", Summary: "New variants and changed styles for any component, inside an element or across an app.", Content: componentLooksPage},
		{Slug: "design-tokens", Title: "Design tokens", Summary: "Write a design system as W3C design tokens for Penpot or Figma, and read their token files back into Go.", Content: designTokensPage},
	} {
		page.Section = Styles
		page.Group = pageGroup
		page.Order = 6 + index
		Register(page)
	}
}
