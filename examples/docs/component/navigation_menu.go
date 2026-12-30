package component

import "time"

func init() {
	Register(ComponentPage{
		Name:        "NavigationMenu",
		Summary:     "A site's main links, some of them opening a panel of further links.",
		AlsoKnownAs: []string{"Navigation bar (Open UI)", "Mega menu", "Site navigation"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicNavigationMenu),
			Demonstrate("Shared viewport", viewportNavigationMenu),
			Demonstrate("Variants", navigationMenuVariants),
			Demonstrate("Sizes", navigationMenuSizes),
			Demonstrate("Vertical", verticalNavigationMenu),
			Demonstrate("Open on click", clickNavigationMenu),
		},
		Parts: []AnatomyPart{
			Anatomy("NavigationMenu", "nav", "The navigation landmark holding the list of entries and their panels."),
			Anatomy("NavigationMenuItem", "li", "One entry: a link, or a trigger and its panel."),
			Anatomy("NavigationMenuTrigger", "button", "Opens and closes its entry's panel, followed by a chevron."),
			Anatomy("NavigationMenuContent", "div", "A panel of further links, a popover placed under its trigger."),
			Anatomy("NavigationMenuLink", "a", "A link, at the top level or in a panel; the current page is marked with aria-current."),
			Anatomy("Viewport", "div", "With Viewport, the one box all panels open in."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Tab", "Moves focus to the entries, and from an open panel's trigger into the panel."),
			Keystroke("Arrow Right, Arrow Left", "Moves between the top-level entries; Arrow Down and Arrow Up when vertical."),
			Keystroke("Enter, Space", "Opens or closes the focused entry's panel, or follows the focused link."),
			Keystroke("Arrow Down", "Opens the focused entry's panel and moves into it."),
			Keystroke("Arrow Down, Arrow Up, Home, End", "Move between the links of an open panel."),
			Keystroke("Escape", "Closes the open panel and returns focus to its trigger."),
		},
		Accessibility: []string{
			"The menu is a navigation landmark of links, not an ARIA menu, so assistive technology reads it as site navigation.",
			"Each trigger tells whether its panel is open with aria-expanded, and the panel follows the list in the page, so Tab reaches it next.",
			"Panels are popovers: they open on click and close on Escape or a click elsewhere even without JavaScript.",
			"Panels opened by hover wait a moment before opening and closing, so moving the pointer across the bar does not flash them.",
		},
	})
}

func basicNavigationMenu() IsComponent {
	return NavigationMenu(
		NavigationMenuItem("products",
			NavigationMenuTrigger(Text("Products")),
			NavigationMenuContent(
				NavigationMenuLink("#analytics", Text("Analytics")),
				NavigationMenuLink("#automation", Text("Automation")),
				NavigationMenuLink("#reports", Text("Reports")),
			),
		),
		NavigationMenuItem("company",
			NavigationMenuTrigger(Text("Company")),
			NavigationMenuContent(
				NavigationMenuLink("#about", Text("About us")),
				NavigationMenuLink("#careers", Text("Careers")),
			),
		),
		NavigationMenuItem("pricing", NavigationMenuLink("#pricing", Text("Pricing"))),
		NavigationMenuItem("docs", NavigationMenuLink("#docs", Text("Docs")).Current()),
	)
}

func viewportNavigationMenu() IsComponent {
	return SiteNavigationMenu().ID("viewport-menu").Viewport()
}

func navigationMenuVariants() IsComponent {
	return Stack(
		SiteNavigationMenu().ID("subtle-menu").VariantSubtle(),
		SiteNavigationMenu().ID("solid-menu").VariantSolid(),
		SiteNavigationMenu().ID("plain-menu").VariantPlain(),
	).Gap(6)
}

func navigationMenuSizes() IsComponent {
	return Stack(
		SiteNavigationMenu().ID("small-menu").SizeSmall(),
		SiteNavigationMenu().ID("medium-menu").SizeMedium(),
		SiteNavigationMenu().ID("large-menu").SizeLarge(),
	).Gap(6)
}

func verticalNavigationMenu() IsComponent {
	return NavigationMenu(
		NavigationMenuItem("dashboard", NavigationMenuLink("#dashboard", Text("Dashboard")).Current()),
		NavigationMenuItem("projects",
			NavigationMenuTrigger(Text("Projects")),
			NavigationMenuContent(
				NavigationMenuLink("#active", Text("Active")),
				NavigationMenuLink("#archived", Text("Archived")),
				NavigationMenuLink("#templates", Text("Templates")),
			),
		),
		NavigationMenuItem("reports", NavigationMenuLink("#reports", Text("Reports"))),
		NavigationMenuItem("settings", NavigationMenuLink("#settings", Text("Settings"))),
	).Label("Sidebar").Vertical()
}

func clickNavigationMenu() IsComponent {
	return SiteNavigationMenu().ID("click-menu").OpenOnClick().Delays(0, 500*time.Millisecond)
}

// siteMenu is the navigation menu the examples above restyle; each copy on
// a page needs its own id.
func SiteNavigationMenu() *NavigationMenuRootComponent {
	return NavigationMenu(
		NavigationMenuItem("products",
			NavigationMenuTrigger(Text("Products")),
			NavigationMenuContent(
				NavigationMenuLink("#analytics", Text("Analytics")),
				NavigationMenuLink("#automation", Text("Automation")),
				NavigationMenuLink("#reports", Text("Reports")),
			),
		),
		NavigationMenuItem("resources",
			NavigationMenuTrigger(Text("Resources")),
			NavigationMenuContent(
				NavigationMenuLink("#guides", Text("Guides")),
				NavigationMenuLink("#blog", Text("Blog")),
				NavigationMenuLink("#community", Text("Community")),
				NavigationMenuLink("#support", Text("Support")),
			),
		),
		NavigationMenuItem("pricing", NavigationMenuLink("#pricing", Text("Pricing"))),
	)
}
