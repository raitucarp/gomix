package contacts

import "strconv"

// Results are the contacts matching the search, a page of them, with what
// the page shows and the pagination. Pagination works out which page
// numbers to show on the server; LinkTo makes each a plain link, written
// by the route with the search kept in it.
func Results(address ContactsAddress, matching []Contact) IsComponent {
	shown, page := pageOf(matching, address.Page)
	if len(shown) == 0 {
		return Box(
			EmptyState(
				EmptyStateTitle(Text("No one matches “"+address.Query+"”")),
				EmptyStateDescription(Text("Try part of a name, an email address or a telephone number.")),
			),
		).Component().Id(resultsAnchor)
	}
	cards := make([]IsComponent, len(shown))
	for index, contact := range shown {
		cards[index] = ContactCard(contact)
	}
	first := (page-1)*pageSize + 1
	summary := "Showing " + strconv.Itoa(first) + "–" + strconv.Itoa(first+len(shown)-1) + " of " + strconv.Itoa(len(matching))
	return Stack(
		StyledText(Text(summary)).ToneMuted(),
		SimpleGrid(cards...).MinChildWidth(Rem(16)).Gap(4),
		Pagination(len(matching)).PageSize(pageSize).Page(page).LinkTo(func(page int) string {
			return ContactsRoute.Href(ContactsAddress{Query: address.Query, Page: page})
		}),
	).Gap(4).Component().Id(resultsAnchor)
}
