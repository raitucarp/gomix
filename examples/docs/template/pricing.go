package template

func init() {
	RegisterTemplate(TemplatePage{
		Slug:    "pricing",
		Order:   2,
		Title:   "Pricing",
		Summary: "Three plans side by side, the middle one marked as the favourite, with the features of each.",
		Render:  PricingTemplate,
		Notes: []string{
			"SimpleGrid with MinChildWidth puts the plans in a row on wide screens and stacks them on narrow ones, with no breakpoints to write.",
			"PricingPlan builds one card, so a plan is one call with its name, price and features.",
			"The favourite plan is raised, wears a badge and takes the purple palette on its button.",
		},
	})
}

// PricingTemplate is a pricing page.
func PricingTemplate() IsComponent {
	return Container(
		Stack(
			Stack(
				Badge(Text("Pricing")).PalettePurple(),
				Heading(Text("Plans that grow with you")).SizeThreeExtraLarge(),
				StyledText(Text("Start free. Upgrade when your site does. Cancel at any time.")).ToneMuted().SizeLarge(),
			).Gap(3).AlignCenter(),
			SimpleGrid(
				PricingPlan(false, "Hobby", "$0", "For side projects and learning.", "One site", "Static generation", "Community support"),
				PricingPlan(true, "Pro", "$12", "For sites with real visitors.", "Ten sites", "Server rendering", "Custom domains", "Email support"),
				PricingPlan(false, "Team", "$40", "For teams that ship together.", "Unlimited sites", "Shared themes", "Roles and audit log", "Priority support"),
			).MinChildWidth(Rem(16)).Gap(6),
		).Gap(12),
	).Component().Py(16)
}

// PricingPlan is one plan's card: whether it is the favourite, its name,
// monthly price, what it is for and its features.
func PricingPlan(favourite bool, name string, price string, purpose string, features ...string) *CardRootComponent {
	var items []*ListItemComponent
	for _, feature := range features {
		items = append(items, ListItem(Text(feature)))
	}
	title := []IsComponent{CardTitle(Text(name))}
	choose := Button(Text("Choose " + name)).VariantOutline()
	if favourite {
		title = append(title, Badge(Text("Most popular")).PalettePurple())
		choose = Button(Text("Choose " + name)).VariantSolid().PalettePurple()
	}
	card := Card(
		CardHeader(
			HStack(title...).JustifyBetween(),
			CardDescription(Text(purpose)),
		),
		CardBody(
			Stack(
				HStack(
					Heading(Text(price)).SizeThreeExtraLarge(),
					StyledText(Text("a month")).ToneMuted(),
				),
				List(items...).IndicatorCheck(),
			).Gap(5),
		),
		CardFooter(choose),
	)
	if favourite {
		return card.VariantElevated()
	}
	return card.VariantOutline()
}
