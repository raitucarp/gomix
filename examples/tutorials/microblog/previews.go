package microblog

import "time"

// samplePost is a post for the documentation's previews.
var samplePost = Post{
	Number: 7, Author: Account{Handle: "aiko", Name: "Aiko Mori"},
	Text:    "Saw a kingfisher by the footbridge. Blue like nothing else.",
	Written: time.Date(2027, time.January, 4, 8, 15, 0, 0, time.UTC), Likes: 3, Liked: true,
}

// SamplePostCard is a post a signed-in reader has liked.
func SamplePostCard() IsComponent {
	return PostCard(samplePost, "marisol")
}

// SampleComposer is the composer sent back with a problem.
func SampleComposer() IsComponent {
	return Composer("", "Write something first.")
}
