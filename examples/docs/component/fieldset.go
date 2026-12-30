package component

func init() {
	Register(ComponentPage{
		Name:        "Fieldset",
		Summary:     "Groups related fields under a legend, with helper and error text, and disables them all at once.",
		AlsoKnownAs: []string{"Field group", "Form section"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicFieldset),
			Demonstrate("Sizes", fieldsetSizes),
			Demonstrate("Error message", invalidFieldset),
			Demonstrate("Disabled", disabledFieldset),
			Demonstrate("Group of choices", fieldsetAroundChoices),
		},
		Parts: []AnatomyPart{
			Anatomy("Fieldset", "fieldset", "Groups the fields; disabling it disables every control inside."),
			Anatomy("FieldsetLegend", "legend", "Names the group."),
			Anatomy("FieldsetHelperText", "div", "Explains the group; describes the fieldset."),
			Anatomy("FieldsetContent", "div", "Lays out the fields."),
			Anatomy("FieldsetErrorText", "div", "Says what is wrong; shown, and describes the fieldset, only while it is invalid."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Tab", "Moves focus through the controls of the group; a disabled fieldset is skipped."),
		},
		Accessibility: []string{
			"It is a native fieldset: screen readers announce the legend as the name of the group when focus enters it.",
			"Helper and error texts are listed in the fieldset's aria-describedby, the error text only while it is invalid.",
			"Disabled uses the native attribute, so every control inside is disabled and left out of the submitted form, without script.",
		},
	})
}

// ShippingAddressFieldset is the address fieldset the size and disabled
// examples show. It prefixes the names of its inputs, so that the fields of
// each copy on a page get their own ids.
func ShippingAddressFieldset(prefix string) *FieldsetRootComponent {
	return Fieldset(
		FieldsetLegend(Text("Shipping address")),
		FieldsetHelperText(Text("Where we deliver your order.")),
		FieldsetContent(
			Field(FieldLabel(Text("Street")), Input().Name(prefix+"-street").AutoComplete("street-address")),
			Field(FieldLabel(Text("City")), Input().Name(prefix+"-city").AutoComplete("address-level2")),
			Field(FieldLabel(Text("Postal code")), Input().Name(prefix+"-postal-code").AutoComplete("postal-code")),
		),
	)
}

func basicFieldset() IsComponent {
	return Fieldset(
		FieldsetLegend(Text("Shipping address")),
		FieldsetHelperText(Text("Where we deliver your order.")),
		FieldsetContent(
			Field(FieldLabel(Text("Street")), Input().Name("shipping-street").AutoComplete("street-address")),
			Field(FieldLabel(Text("City")), Input().Name("shipping-city").AutoComplete("address-level2")),
			Field(FieldLabel(Text("Postal code")), Input().Name("shipping-postal-code").AutoComplete("postal-code")),
		),
	)
}

func fieldsetSizes() IsComponent {
	return Stack(
		ShippingAddressFieldset("small").SizeSmall(),
		ShippingAddressFieldset("medium").SizeMedium(),
		ShippingAddressFieldset("large").SizeLarge(),
	).Gap(10)
}

func invalidFieldset() IsComponent {
	return Fieldset(
		FieldsetLegend(Text("Contact")),
		FieldsetHelperText(Text("Give at least one way to reach you.")),
		FieldsetContent(
			Field(FieldLabel(Text("Email")), Input().TypeEmail().Name("email")),
			Field(FieldLabel(Text("Phone")), Input().TypeTelephone().Name("phone")),
		),
		FieldsetErrorText(Text("Fill in an email address or a phone number.")),
	).Invalid()
}

func disabledFieldset() IsComponent {
	return ShippingAddressFieldset("closed").Disabled()
}

func fieldsetAroundChoices() IsComponent {
	return Fieldset(
		FieldsetLegend(Text("Notifications")),
		FieldsetHelperText(Text("Choose what we may email you about.")),
		FieldsetContent(
			CheckboxGroup(
				Checkbox(Text("Comments on my posts")).Value("comments"),
				Checkbox(Text("New followers")).Value("followers"),
				Checkbox(Text("Monthly newsletter")).Value("newsletter"),
			).Name("notifications").DefaultValue("comments"),
		),
	)
}
