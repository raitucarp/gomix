package gallery

import "fmt"

// PosterCard is a poster in the grid: its picture, its title and place,
// its price and a button that opens it in the lightbox.
func PosterCard(poster Poster) IsComponent {
	return Card(
		poster.Picture(),
		CardHeader(
			CardTitle(Text(poster.Title)),
			CardDescription(Text(poster.Place)),
		),
		CardFooter(
			Stack(
				StyledText(Text(fmt.Sprintf("€%d", poster.Price))).WeightSemibold(),
				lightbox(poster),
			).DirectionRow().JustifyBetween().AlignCenter(),
		),
	).Component().OverflowHidden()
}

// posterGrid lays the cards out in as many columns as fit, each at least
// 16rem wide: one on a phone, three on a wide screen, with no breakpoint
// to choose.
func posterGrid() IsComponent {
	cards := make([]IsComponent, 0, len(posters))
	for _, poster := range posters {
		cards = append(cards, PosterCard(poster))
	}
	return SimpleGrid(cards...).MinChildWidth(Rem(16)).Gap(6)
}
