package contacts

import "strconv"

// ContactCard is one contact, with links that write to them or call them,
// and a button that deletes them. The button is a form of its own: it
// posts its name and value, the contact's number, so no hidden field is
// needed.
func ContactCard(contact Contact) IsComponent {
	remove := Form(
		Button(LuTrash2(), Text("Delete")).TypeSubmit().VariantGhost().PaletteRed().SizeSmall().
			Name(deleteField).Value(strconv.Itoa(contact.Number)),
	).Action(string(ContactsRoute.Path())).MethodPost()
	return Card(
		CardHeader(
			Stack(
				Avatar(contact.Name).PaletteTeal(),
				CardTitle(Text(contact.Name)),
			).DirectionRow().Gap(3).AlignCenter(),
		),
		CardBody(
			Stack(
				Stack(Icon(LuMail()).SizeSm(), Link(Text(contact.Email)).Href("mailto:"+contact.Email)).DirectionRow().Gap(2).AlignCenter(),
				Stack(Icon(LuPhone()).SizeSm(), Link(Text(contact.Phone)).Href("tel:"+contact.Phone)).DirectionRow().Gap(2).AlignCenter(),
			).Gap(2),
		),
		CardFooter(remove),
	)
}
