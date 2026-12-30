package icon

import (
	"slices"
	"strconv"
	"strings"
)

// The parts of the table of icon sets.
const (
	setTableHeading = "heading"
	setTableCell    = "cell"
	setTableLink    = "link"
)

// setTableRecipe styles the table of icon sets: one CSS rule per part,
// however many sets there are.
var setTableRecipe = NewRecipe("icon-sets",
	RecipeBase(
		RootStyle(WFull(), Mb(8)),
		PartStyle(setTableHeading, Px(3), Py(2), TextXs(), Uppercase(), TrackingWide(), TextColor(TokenFgMuted), TextLeft()),
		PartStyle(setTableCell, Px(3), Py(2), TextSm(), BorderT(), BorderColor(TokenBorder)),
		PartStyle(setTableLink, TextColor(TokenPaletteFg), FontMedium()),
	),
)

// setTable lists every icon set by title, with its name prefix, number of
// icons and licence, each linked to its page.
func setTable() *HtmlElement {
	sets := slices.SortedFunc(slices.Values(registeredSets), func(first, second IconSetPage) int {
		return strings.Compare(strings.ToLower(first.Title), strings.ToLower(second.Title))
	})
	head := Tr().Element()
	for _, column := range []string{"Set", "Prefix", "Icons", "Licence"} {
		head.Children(setTableRecipe.Part(Th(Text(column)).Element(), setTableHeading))
	}
	body := TBody().Element()
	for _, set := range sets {
		link := setTableRecipe.Part(A(Text(set.Title)).Href(set.path()).Element(), setTableLink)
		body.Children(Tr(
			setTableRecipe.Part(Td(link).Element(), setTableCell),
			setTableRecipe.Part(Td(Text(set.Prefix)).Element(), setTableCell),
			setTableRecipe.Part(Td(Text(strconv.Itoa(len(iconLists[set.Directory].icons)))).Element(), setTableCell),
			setTableRecipe.Part(Td(Text(set.Licence)).Element(), setTableCell),
		))
	}
	return setTableRecipe.Part(Table(THead(head), body).Element(), RootPart)
}
