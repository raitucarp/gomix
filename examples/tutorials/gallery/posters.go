package gallery

// posters are the prints in the shop, in the order the grid shows them.
var posters = []Poster{
	{Slug: "harbour", Title: "Harbour at dawn", Place: "Porto", Description: "A white sailing boat on a dark blue sea under an orange sky, with a pale sun low behind it.", Price: 35},
	{Slug: "dunes", Title: "Dunes at noon", Place: "Erg Chebbi", Description: "Three bands of golden sand dunes under a clear blue sky and a pale sun.", Price: 30},
	{Slug: "forest", Title: "Pine forest", Place: "Black Forest", Description: "Four dark green pines on a hill under a yellow sun and a pale green sky.", Price: 30},
	{Slug: "glacier", Title: "Glacier bay", Place: "Jökulsárlón", Description: "Grey mountains with snowy peaks above a blue bay where small icebergs float.", Price: 40},
	{Slug: "lighthouse", Title: "Lighthouse by night", Place: "Fanad Head", Description: "A white lighthouse with red bands shining a beam across a dark teal night sky.", Price: 35},
	{Slug: "meadow", Title: "Summer meadow", Place: "Cotswolds", Description: "Rolling green hills with orange and yellow flowers under a large yellow sun.", Price: 25},
}

// favourites are the posters the carousel at the top of the page shows.
var favourites = []string{"glacier", "harbour", "lighthouse"}

// posterNamed finds a poster by its slug.
func posterNamed(slug string) (Poster, bool) {
	for _, poster := range posters {
		if poster.Slug == slug {
			return poster, true
		}
	}
	return Poster{}, false
}
