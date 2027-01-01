package shortener

import "fmt"

// recentLinks lists the newest short links with where they lead and how
// often they have been followed. A data list pairs each label with its
// value, for screen readers as well as the eye.
func recentLinks(recent []ShortLink) IsComponent {
	if len(recent) == 0 {
		return EmptyState(
			EmptyStateTitle(Text("No links yet")),
			EmptyStateDescription(Text("Shorten a link and it appears here.")),
		)
	}
	items := make([]*DataListItemComponent, 0, len(recent))
	for _, link := range recent {
		address := ShortRoute.Href(ShortAddress{Code: link.Code})
		items = append(items, DataListItem(
			DataListItemLabel(Link(Text(address)).Href(address)),
			DataListItemValue(Stack(
				StyledText(Text(link.Target)).Truncate(),
				Badge(Text(visits(link.Visits))).PaletteTeal(),
			).DirectionRow().Gap(3).AlignCenter()),
		))
	}
	return DataList(items...).Divided()
}

// visits counts visits in words.
func visits(count int) string {
	if count == 1 {
		return "1 visit"
	}
	return fmt.Sprintf("%d visits", count)
}
