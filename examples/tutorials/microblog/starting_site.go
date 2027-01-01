package microblog

import (
	"crypto/rand"
	"time"
)

// The app's accounts, sessions and posts, started with some neighbours
// who have been posting.
var (
	directory = NewDirectory()
	sessions  = NewSessions()
	feed      = startingFeed(directory, time.Now())
)

// startingFeed opens three accounts with passwords no one knows, so no
// one can sign in as them, and fills the feed with their posts over the
// last days.
func startingFeed(directory *Directory, now time.Time) *Feed {
	for handle, name := range map[string]string{"marisol": "Marisol Vega", "tomasz": "Tomasz Nowak", "aiko": "Aiko Mori"} {
		directory.Register(handle, name, rand.Text())
	}
	started := NewFeed(directory)
	posts := []struct{ author, text string }{
		{"marisol", "The bakery on Quay Street has cardamom buns on Saturdays. Go early."},
		{"tomasz", "Finished the bookshelf. Only one screw left over, which I am choosing not to worry about."},
		{"aiko", "First frost on the allotment this morning. The kale does not mind at all."},
		{"marisol", "Does anyone know a cobbler who still resoles boots?"},
		{"tomasz", "Ferry was cancelled, so the walk home along the river it is. No complaints."},
		{"aiko", "Planting garlic today: the old saying is shortest day in, longest day out."},
		{"marisol", "Library book sale this weekend. I came back with eleven. I went in for one."},
		{"tomasz", "Learning to sharpen kitchen knives on a stone. Tomatoes beware."},
		{"aiko", "Saw a kingfisher by the footbridge. Blue like nothing else."},
		{"marisol", "Tried the new ramen place: the broth is worth the queue."},
		{"tomasz", "Bike lights charged, tyres pumped. Winter commuting season is on."},
		{"aiko", "Seed catalogues arrived. This is the best week of the year."},
	}
	for index, post := range posts {
		started.Publish(post.author, post.text, now.Add(-time.Duration(len(posts)-index)*5*time.Hour))
	}
	return started
}
