package gallery

// Poster is one print in the shop: the slug that names its file, a title,
// the place it shows, a description for readers who cannot see it, and a
// price in euros.
type Poster struct {
	Slug        string
	Title       string
	Place       string
	Description string
	Price       int
}

// Every poster is drawn at the same size, so the page can reserve its
// space before the image arrives and nothing jumps as it loads.
const (
	posterWidth  = 800
	posterHeight = 1000
)

// Address is where the server answers with the poster's image: Assets
// serves public/posters/harbour.svg at /public/posters/harbour.svg.
func (poster Poster) Address() string {
	return "/public/posters/" + poster.Slug + ".svg"
}

// Picture is the poster's image, with its description as the alternative
// text and its size, so the browser keeps its place while it loads.
func (poster Poster) Picture() *ImageRootComponent {
	return Image(poster.Address(), poster.Description).Dimensions(posterWidth, posterHeight)
}
