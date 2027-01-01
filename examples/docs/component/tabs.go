package component

import "github.com/raitucarp/gomix/element"

func init() {
	Register(ComponentPage{
		Name:        "Tabs",
		Summary:     "A row of tabs, each showing its own panel of content in the same place.",
		AlsoKnownAs: []string{"Tab list", "Tab panel", "Tabs (Open UI)"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicTabs),
			Demonstrate("Variants", tabsVariants),
			Demonstrate("Sizes", tabsSizes),
			Demonstrate("Moving indicator", indicatorTabs),
			Demonstrate("Fitted", fittedTabs),
			Demonstrate("Vertical", verticalTabs),
			Demonstrate("Disabled tab and manual activation", disabledTab),
			Demonstrate("Palettes", tabsPalettes),
		},
		Parts: []AnatomyPart{
			Anatomy("Tabs", "div", "Holds the list and the panels, and which tab is selected."),
			Anatomy("TabsList", "div", "The row of tabs, with role tablist."),
			Anatomy("TabsTrigger", "button", "One tab, with role tab; selects its panel."),
			Anatomy("TabsContent", "div", "One panel, with role tabpanel; shown while its tab is selected."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Tab", "Moves focus to the selected tab, then into its panel."),
			Keystroke("Arrow Right, Arrow Left", "Moves to the next or previous tab, wrapping round; Arrow Down and Arrow Up when vertical."),
			Keystroke("Home, End", "Moves to the first or last tab."),
			Keystroke("Enter, Space", "Selects the focused tab, when tabs are activated manually."),
		},
		Accessibility: []string{
			"Follows the WAI-ARIA tabs pattern: each tab controls its panel, and each panel is labelled by its tab.",
			"The selected tab and its panel are rendered on the server, so the page is right before any script runs.",
			"Only the selected tab is in the focus order; disabled tabs are skipped by the arrow keys.",
			"Each panel is focusable, so readers can reach panels with no focusable content.",
		},
	})
}

func basicTabs() IsComponent {
	return Tabs(
		TabsList(
			TabsTrigger("account", Text("Account")),
			TabsTrigger("password", Text("Password")),
			TabsTrigger("billing", Text("Billing")),
		),
		TabsContent("account", Text("Change your name, email address and photo.")),
		TabsContent("password", Text("Choose a new password, at least twelve characters long.")),
		TabsContent("billing", Text("See your plan, invoices and payment method.")),
	).Id("basic-tabs")
}

func tabsVariants() IsComponent {
	return Stack(
		SettingsTabs("line-tabs").VariantLine(),
		SettingsTabs("subtle-tabs").VariantSubtle(),
		SettingsTabs("enclosed-tabs").VariantEnclosed(),
		SettingsTabs("outline-tabs").VariantOutline(),
		SettingsTabs("plain-tabs").VariantPlain(),
	).Gap(8)
}

func tabsSizes() IsComponent {
	return Stack(
		SettingsTabs("small-tabs").SizeSmall(),
		SettingsTabs("medium-tabs").SizeMedium(),
		SettingsTabs("large-tabs").SizeLarge(),
	).Gap(8)
}

func indicatorTabs() IsComponent {
	return Stack(
		Tabs(
			TabsList(
				TabsTrigger("overview", Text("Overview")),
				TabsTrigger("activity", Text("Activity")),
				TabsTrigger("settings", Text("Settings")),
			).Indicator(),
			TabsContent("overview", Text("The indicator slides to the selected tab.")),
			TabsContent("activity", Text("No activity this week.")),
			TabsContent("settings", Text("Notifications are on.")),
		).Id("indicator-tabs"),
		Tabs(
			TabsList(
				TabsTrigger("overview", Text("Overview")),
				TabsTrigger("activity", Text("Activity")),
				TabsTrigger("settings", Text("Settings")),
			).Indicator(),
			TabsContent("overview", Text("In the enclosed variant the indicator is the raised tab.")),
			TabsContent("activity", Text("No activity this week.")),
			TabsContent("settings", Text("Notifications are on.")),
		).Id("enclosed-indicator-tabs").VariantEnclosed(),
	).Gap(8)
}

func fittedTabs() IsComponent {
	return SettingsTabs("fitted-tabs").Fitted().VariantEnclosed()
}

func verticalTabs() IsComponent {
	return Tabs(
		TabsList(
			TabsTrigger("general", Text("General")),
			TabsTrigger("appearance", Text("Appearance")),
			TabsTrigger("notifications", Text("Notifications")),
			TabsTrigger("privacy", Text("Privacy")),
		),
		TabsContent("general", Text("Language, time zone and start page.")),
		TabsContent("appearance", Text("Theme, font size and density.")),
		TabsContent("notifications", Text("Email, push and digest settings.")),
		TabsContent("privacy", Text("Who can see your profile and activity.")),
	).Id("vertical-tabs").Vertical().DefaultValue("appearance")
}

func disabledTab() IsComponent {
	return Tabs(
		TabsList(
			TabsTrigger("draft", Text("Draft")),
			TabsTrigger("review", Text("In review")),
			TabsTrigger("published", Text("Published")).Disabled(),
		),
		TabsContent("draft", Text("Arrow keys move focus; Enter or Space selects.")),
		TabsContent("review", Text("Two reviewers have been asked.")),
		TabsContent("published", Text("Not published yet.")),
	).Id("manual-tabs").ManualActivation()
}

func tabsPalettes() IsComponent {
	return Stack(
		SettingsTabs("blue-tabs").PaletteBlue(),
		SettingsTabs("green-tabs").VariantSubtle().PaletteGreen(),
		SettingsTabs("pink-tabs").VariantEnclosed().PalettePink(),
	).Gap(8)
}

// SettingsTabs is the tabs the examples above restyle; each copy on a page
// needs its own id.
func SettingsTabs(id string) *TabsRootComponent {
	return Tabs(
		TabsList(
			TabsTrigger("profile", Text("Profile")),
			TabsTrigger("team", Text("Team")),
			TabsTrigger("billing", Text("Billing")),
		),
		TabsContent("profile", Text("Your name and photo.")),
		TabsContent("team", Text("Invite and remove members.")),
		TabsContent("billing", Text("Plan and invoices.")),
	).Id(element.ElementIdentifier(element.ElementIdentifier(id)))
}
