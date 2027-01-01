package guestbook

// entryList shows the entries, newest first, under one identifier: htmx
// replaces the whole list by it when someone signs.
func entryList(entries []Entry) IsComponent {
	cards := make([]IsComponent, 0, len(entries))
	for _, entry := range entries {
		cards = append(cards, EntryCard(entry))
	}
	return Stack(cards...).Gap(4).Component().Id(entriesId)
}

// EntryCard is one entry: the signer's initials, name and date, and the
// message. Text escapes what it writes, so a message with HTML in it shows
// the HTML as text and runs nothing.
func EntryCard(entry Entry) IsComponent {
	return Card(
		CardHeader(
			Stack(
				Avatar(entry.Name).PaletteTeal(),
				Stack(
					CardTitle(Text(entry.Name)),
					CardDescription(Text(entry.Signed.Format("2 January 2006, 15:04"))),
				).Gap(1),
			).DirectionRow().Gap(3).AlignCenter(),
		),
		CardBody(Text(entry.Message)),
	)
}
