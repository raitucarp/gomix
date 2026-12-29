package component

func init() {
	Register(ComponentPage{
		Name:        "Alert",
		Summary:     "A message in the flow of the page that tells the reader something important.",
		AlsoKnownAs: []string{"Callout", "Banner", "Notice"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicAlert),
			Demonstrate("Statuses", alertStatuses),
			Demonstrate("Variants", alertVariants),
			Demonstrate("Sizes", alertSizes),
			Demonstrate("With a description", describedAlert),
			Demonstrate("Custom icon and palette", customAlert),
			Demonstrate("Closable", closableAlert),
		},
		Parts: []AnatomyPart{
			Anatomy("Alert", "div", "The message, with the status role; alert for warnings and errors."),
			Anatomy("Indicator", "span", "The status icon, hidden from assistive technology."),
			Anatomy("AlertTitle", "div", "The message in a few words."),
			Anatomy("AlertDescription", "div", "The detail under the title."),
			Anatomy("Close button", "button", "Hides the alert, when it is Closable."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Tab", "Moves focus to the close button and links in the alert."),
		},
		Accessibility: []string{
			"Info, success and neutral alerts have the status role and are announced politely; warning and error alerts have the alert role and are announced at once.",
			"Rendered with the page, an alert is read in order like the rest of the content; roles announce alerts that are added later.",
			"The icon repeats the status for sighted readers and is hidden from assistive technology.",
		},
	})
}

func basicAlert() IsComponent {
	return Alert(AlertTitle(Text("Your trial ends in three days.")))
}

func alertStatuses() IsComponent {
	return Div(
		Alert(AlertTitle(Text("A new version is available."))).StatusInfo(),
		Alert(AlertTitle(Text("Your profile is saved."))).StatusSuccess(),
		Alert(AlertTitle(Text("Your storage is almost full."))).StatusWarning(),
		Alert(AlertTitle(Text("The payment did not go through."))).StatusError(),
		Alert(AlertTitle(Text("Maintenance is planned for Sunday."))).StatusNeutral(),
	).Element().Style(CssGrid(), Gap(3))
}

func alertVariants() IsComponent {
	return Div(
		Alert(AlertTitle(Text("Subtle"))).StatusSuccess().VariantSubtle(),
		Alert(AlertTitle(Text("Surface"))).StatusSuccess().VariantSurface(),
		Alert(AlertTitle(Text("Outline"))).StatusSuccess().VariantOutline(),
		Alert(AlertTitle(Text("Solid"))).StatusSuccess().VariantSolid(),
	).Element().Style(CssGrid(), Gap(3))
}

func alertSizes() IsComponent {
	return Div(
		Alert(AlertTitle(Text("Small"))).SizeSmall(),
		Alert(AlertTitle(Text("Medium"))).SizeMedium(),
		Alert(AlertTitle(Text("Large"))).SizeLarge(),
	).Element().Style(CssGrid(), Gap(3))
}

func describedAlert() IsComponent {
	return Alert(
		AlertTitle(Text("Payment failed")),
		AlertDescription(Text("Your card was declined. Try another card or contact your bank.")),
	).StatusError()
}

func customAlert() IsComponent {
	return Alert(
		AlertTitle(Text("You earned a badge")),
		AlertDescription(Text("Ten reviews written this month.")),
	).Icon(RenderGlyph(GlyphStar)).PalettePurple()
}

func closableAlert() IsComponent {
	return Alert(
		AlertTitle(Text("Cookies keep you signed in.")),
		AlertDescription(Text("No tracking, no advertising.")),
	).StatusInfo().Closable("Dismiss")
}
