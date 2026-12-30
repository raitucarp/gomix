package icon

import (
	"slices"
	"strconv"
	"strings"
)

// setGallery shows every icon set as a card, by title: a few of its
// icons, its name and what it is, and its prefix, size and licence. The
// sample icons are the same few things in every set that draws them, so
// the cards compare the sets' styles side by side.
func setGallery() IsComponent {
	sets := slices.SortedFunc(slices.Values(registeredSets), func(first, second IconSetPage) int {
		return strings.Compare(strings.ToLower(first.Title), strings.ToLower(second.Title))
	})
	cards := make([]IsComponent, 0, len(sets))
	for _, entry := range sets {
		cards = append(cards, setCard(entry))
	}
	return Gallery(cards...)
}

// setCard is one icon set on the overview, linking to its page.
func setCard(entry IconSetPage) IsComponent {
	icons := iconLists[entry.Directory].icons
	strip := Div().Element().Style(sampleStripStyle...)
	for _, sample := range samplesOf(icons, entry.Prefix) {
		picture := sample.Icon().Element()
		picture.AddAttribute("width", sampleIconSize)
		picture.AddAttribute("height", sampleIconSize)
		picture.AddAttribute("aria-hidden", "true")
		strip.Children(picture)
	}
	facts := Div(
		Span(Text(entry.Prefix)).Element().Style(prefixStyle...),
		Span(Text(strconv.Itoa(len(icons))+" icons")).Element().Style(factStyle...),
		Span(Text(entry.Licence)).Element().Style(factStyle...),
	).Element().Style(factsStyle...)
	card := Card(
		CardMedia(strip),
		CardHeader(CardTitle(Text(entry.Title)), CardDescription(Text(entry.Summary)), facts),
	).VariantOutline()
	card.Element().Style(setCardStyle...)
	return A(card).Href(entry.path()).Element().Aria("label", entry.Title).Element().Style(setLinkStyle...)
}

// sampleSubjects are what a card's sample icons show, in order, when its
// collection draws them, each under the names collections give it.
var sampleSubjects = [][]string{
	{"house", "home"}, {"search", "magnifying"}, {"heart"}, {"star"}, {"settings", "gear", "cog"}, {"user", "person"},
}

// sampleCount is how many icons a card shows.
const sampleCount = 6

// samplesOf picks a collection's sample icons: the icon that best names
// each subject, the shortest name winning a tie, then icons spread evenly over the collection until there
// are enough, for collections of logos or weather that draw none of the
// subjects.
func samplesOf(icons []GalleryIcon, prefix string) []GalleryIcon {
	var picked []GalleryIcon
	taken := map[string]bool{}
	for _, subject := range sampleSubjects {
		best, bestRank := GalleryIcon{}, 0
		for _, candidate := range icons {
			if taken[candidate.Name] {
				continue
			}
			rank := 0
			for _, word := range subject {
				rank = max(rank, subjectRank(strings.ToLower(strings.TrimPrefix(candidate.Name, prefix)), word))
			}
			if rank > bestRank || (rank == bestRank && rank > 0 && len(candidate.Name) < len(best.Name)) {
				best, bestRank = candidate, rank
			}
		}
		if bestRank > 0 {
			picked = append(picked, best)
			taken[best.Name] = true
		}
	}
	for step := 0; len(picked) < sampleCount && step < len(icons); step++ {
		candidate := icons[step*len(icons)/sampleCount%len(icons)]
		if !taken[candidate.Name] {
			picked = append(picked, candidate)
			taken[candidate.Name] = true
		}
	}
	return picked
}

// subjectRank says how well an icon's name, without its prefix and in
// lower case, names a subject: 3 for the subject itself, 2 for a name
// that starts with it (house-outline), 1 for one that holds it, 0 for none.
func subjectRank(name string, subject string) int {
	switch {
	case name == subject:
		return 3
	case strings.HasPrefix(name, subject):
		return 2
	case strings.Contains(name, subject):
		return 1
	}
	return 0
}

// sampleIconSize is the width and height of a sample icon, in pixels.
const sampleIconSize = "28"

var (
	setLinkStyle     = []ApplyProp{Block(), NoUnderline(), TextColor(TokenInk), RoundedXl(), HFull()}
	setCardStyle     = []ApplyProp{HFull(), OverflowHidden(), TransitionColors(), Hover(BorderColor(TokenPaletteEdge))}
	sampleStripStyle = []ApplyProp{
		CssGrid(), GridCols(6), PlaceItemsCenter(), Gap(2), Px(5), Py(6),
		BgColor(TokenSurfaceSoft), BorderB(), BorderColor(TokenEdgeFaint), TextColor(TokenInk),
	}
	factsStyle  = []ApplyProp{CssFlex(), FlexWrap(), Gap(1.5), Mt(3)}
	prefixStyle = []ApplyProp{
		Px(2), Py(0.5), RoundedMd(), FontMono(), TextXs(), FontSemibold(), TextColor(TokenPaletteInk), BgColor(TokenPaletteSurfaceSoft),
	}
	factStyle = []ApplyProp{
		Px(2), Py(0.5), RoundedMd(), TextXs(), TextColor(TokenInkSoft), Border(), BorderColor(TokenEdgeFaint), TabularNums(),
	}
)
