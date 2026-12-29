package blog

// posts are the articles of the blog, newest first.
var posts = []Post{
	{
		Slug:      "growing-tomatoes-on-a-balcony",
		Title:     "Growing tomatoes on a balcony",
		Published: "12 March 2026",
		Summary:   "Six plants, two square metres and a summer of salads.",
		Paragraphs: []string{
			"A balcony facing south gets more sun than most gardens. Tomatoes love it, as long as the pots are deep and the watering never stops.",
			"Choose cordon varieties that grow up rather than out, and tie them to canes as they climb. Pinch out the side shoots every week.",
			"Water in the morning, feed once a week when the first fruits set, and pick them the moment they colour.",
		},
	},
	{
		Slug:      "a-week-of-bread",
		Title:     "A week of bread",
		Published: "28 February 2026",
		Summary:   "One starter, seven loaves, and what each day taught me.",
		Paragraphs: []string{
			"A sourdough starter is flour, water and patience. Mine took nine days to double reliably, and then it never stopped.",
			"The first loaves were dense. Longer proving in a warm kitchen fixed that; a hotter oven fixed the pale crust.",
			"By the seventh day the routine took ten minutes of work spread over a day, and the bread was better than the bakery's.",
		},
	},
	{
		Slug:      "mending-a-wool-jumper",
		Title:     "Mending a wool jumper",
		Published: "9 February 2026",
		Summary:   "Visible mending turns a moth hole into a pattern.",
		Paragraphs: []string{
			"Darning is weaving on a small scale: lay threads one way across the hole, then weave across them the other way.",
			"Pick a yarn of the same weight in a colour that stands out. A darning mushroom keeps the knit stretched while you work.",
		},
	},
}

// findPost returns the post with the given slug.
func findPost(slug string) (Post, bool) {
	for _, post := range posts {
		if post.Slug == slug {
			return post, true
		}
	}
	return Post{}, false
}
