package template

func init() {
	RegisterTemplate(TemplatePage{
		Slug:    "settings",
		Order:   4,
		Title:   "Settings",
		Summary: "An account settings page in tabs: profile, notifications and a danger zone.",
		Render:  SettingsTemplate,
		Notes: []string{
			"Tabs keeps each group of settings on its own panel and works with the arrow keys.",
			"Fieldset groups the notification switches under one legend.",
			"The danger zone's button takes the red palette, so it warns without extra styles.",
		},
	})
}

// SettingsTemplate is an account settings page.
func SettingsTemplate() IsComponent {
	return Container(
		Stack(
			Stack(
				Heading(Text("Settings")).SizeExtraExtraLarge(),
				StyledText(Text("Manage your profile and how we reach you.")).ToneMuted(),
			).Gap(1),
			Tabs(
				TabsList(
					TabsTrigger("profile", Icon(LuUser()), Text("Profile")),
					TabsTrigger("notifications", Icon(LuBell()), Text("Notifications")),
					TabsTrigger("danger", Icon(LuTriangleAlert()), Text("Danger zone")),
				),
				TabsContent("profile", SettingsProfile()),
				TabsContent("notifications", SettingsNotifications()),
				TabsContent("danger", SettingsDangerZone()),
			).Id("settings").VariantLine().Scrollable(),
		).Gap(8),
	).SizeMedium().Component().Py(10)
}

// SettingsProfile is the profile panel.
func SettingsProfile() IsComponent {
	return Card(
		CardBody(
			Stack(
				HStack(
					Avatar("Ada Lovelace").SizeExtraLarge(),
					Button(Text("Change photo")).VariantOutline().SizeSmall(),
				).Gap(4),
				Field(FieldLabel(Text("Name")), Input().Name("name").Value("Ada Lovelace")),
				Field(
					FieldLabel(Text("Email")),
					Input().TypeEmail().Name("email").Value("ada@example.com"),
					FieldHelperText(Text("We send receipts and sign-in links here.")),
				),
				Field(FieldLabel(Text("About you")), Textarea().Name("about").Placeholder("A line or two for your profile.")),
			).Gap(5),
		),
		CardFooter(Button(Text("Save changes")).VariantSolid()),
	).VariantOutline()
}

// SettingsNotifications is the notifications panel.
func SettingsNotifications() IsComponent {
	return Card(
		CardBody(
			Fieldset(
				FieldsetLegend(Text("Email me when")),
				FieldsetContent(
					Stack(
						Switch(Text("Someone replies to my post")).Name("replies").Checked(),
						Switch(Text("A new version of gomix ships")).Name("releases").Checked(),
						Switch(Text("There is news about my plan")).Name("billing"),
					).Gap(4),
				),
			),
		),
	).VariantOutline()
}

// SettingsDangerZone is the panel for what cannot be undone.
func SettingsDangerZone() IsComponent {
	return Card(
		CardHeader(
			CardTitle(Text("Delete your account")),
			CardDescription(Text("Your sites, themes and invoices are removed for good. This cannot be undone.")),
		),
		CardFooter(Button(Icon(LuTrash2()), Text("Delete account")).VariantSolid().PaletteRed()),
	).VariantOutline()
}
