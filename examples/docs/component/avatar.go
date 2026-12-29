package component

func init() {
	Register(ComponentPage{
		Name:        "Avatar",
		Summary:     "A picture of a person or an organisation, with their initials when there is none.",
		AlsoKnownAs: []string{"Profile picture", "User image", "Avatar (Open UI)"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicAvatar),
			Demonstrate("Initials", avatarInitials),
			Demonstrate("Fallback when the picture fails", avatarImageFallback),
			Demonstrate("Variants", avatarVariants),
			Demonstrate("Sizes", avatarSizes),
			Demonstrate("Shapes", avatarShapes),
			Demonstrate("Palette from the name", avatarPaletteFromName),
			Demonstrate("Icon", avatarWithIcon),
			Demonstrate("Status", avatarStatuses),
			Demonstrate("Group", avatarGroup),
		},
		Parts: []AnatomyPart{
			Anatomy("Avatar", "span", "The frame, announced as an image named after the person."),
			Anatomy("fallback", "span", "The initials, or a figure icon, shown until the picture loads or when it fails."),
			Anatomy("image", "img", "The picture, over the fallback."),
			Anatomy("status", "span", "A dot showing whether the person is online."),
			Anatomy("AvatarGroup", "div", "A row of overlapping avatars, with a \"+n\" avatar for the rest."),
		},
		Accessibility: []string{
			"An avatar with a name is a role=\"img\" element labelled with the name; its initials and picture are hidden from assistive technology, so the name is read once.",
			"An avatar without a name is decorative and hidden from assistive technology.",
			"A status is added to the label, such as \"Ada Lovelace (online)\", so it is not shown by colour alone.",
			"Initials are worked out in Go from the first and last words of the name, and a palette can be picked from the name, so each person keeps the same colour on every page.",
		},
	})
}

func basicAvatar() IsComponent {
	return Avatar("Ada Lovelace").Image("https://picsum.photos/id/64/128/128")
}

func avatarInitials() IsComponent {
	return Div(
		Avatar("Ada Lovelace"),
		Avatar("Grace Brewster Murray Hopper"),
		Avatar("Linus"),
		Avatar(""),
	).Element().Style(CssFlex(), Gap(3))
}

func avatarImageFallback() IsComponent {
	return Avatar("Alan Turing").Image("/missing-portrait.jpg")
}

func avatarVariants() IsComponent {
	return Div(
		Avatar("Ada Lovelace").VariantSubtle(),
		Avatar("Ada Lovelace").VariantSolid(),
		Avatar("Ada Lovelace").VariantOutline(),
	).Element().Style(CssFlex(), Gap(3))
}

func avatarSizes() IsComponent {
	return Div(
		Avatar("Ada Lovelace").SizeExtraExtraSmall(),
		Avatar("Ada Lovelace").SizeExtraSmall(),
		Avatar("Ada Lovelace").SizeSmall(),
		Avatar("Ada Lovelace").SizeMedium(),
		Avatar("Ada Lovelace").SizeLarge(),
		Avatar("Ada Lovelace").SizeExtraLarge(),
		Avatar("Ada Lovelace").SizeExtraExtraLarge(),
	).Element().Style(CssFlex(), ItemsCenter(), Gap(3))
}

func avatarShapes() IsComponent {
	return Div(
		Avatar("Ada Lovelace").ShapeFull(),
		Avatar("Ada Lovelace").ShapeRounded(),
		Avatar("Ada Lovelace").ShapeSquare(),
	).Element().Style(CssFlex(), Gap(3))
}

func avatarPaletteFromName() IsComponent {
	return Div(
		Avatar("Ada Lovelace").PaletteFromName(),
		Avatar("Grace Hopper").PaletteFromName(),
		Avatar("Alan Turing").PaletteFromName(),
		Avatar("Katherine Johnson").PaletteFromName(),
		Avatar("Edsger Dijkstra").PaletteFromName(),
	).Element().Style(CssFlex(), Gap(3))
}

func avatarWithIcon() IsComponent {
	return Div(
		Avatar("Acme Corporation").Icon(Icon(LuBuilding())).PaletteBlue(),
		Avatar("Support team").Icon(Icon(LuHeadphones())).VariantSolid().PaletteGreen(),
	).Element().Style(CssFlex(), Gap(3))
}

func avatarStatuses() IsComponent {
	return Div(
		Avatar("Ada Lovelace").StatusOnline(),
		Avatar("Grace Hopper").StatusAway(),
		Avatar("Alan Turing").StatusBusy(),
		Avatar("Edsger Dijkstra").StatusOffline(),
	).Element().Style(CssFlex(), Gap(3))
}

func avatarGroup() IsComponent {
	return AvatarGroup(
		Avatar("Ada Lovelace").Image("https://picsum.photos/id/64/128/128"),
		Avatar("Grace Hopper").PaletteFromName(),
		Avatar("Alan Turing").PaletteFromName(),
		Avatar("Katherine Johnson").PaletteFromName(),
		Avatar("Edsger Dijkstra").PaletteFromName(),
	).Max(3)
}
