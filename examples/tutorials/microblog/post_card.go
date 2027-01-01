package microblog

import "strconv"

// PostCard is a post: who wrote it, linking to their page, when, what it
// says, and its likes.
func PostCard(post Post, reader string) IsComponent {
	profile := ProfileRoute.Href(ProfileAddress{Handle: post.Author.Handle})
	return Card(
		CardHeader(
			Stack(
				Avatar(post.Author.Name).PaletteTeal(),
				Stack(
					Link(Text(post.Author.Name)).Href(profile).VariantPlain().Component().FontBold(),
					StyledText(Text("@"+post.Author.Handle+" · "), FormatDate(post.Written).DateStyleMedium().TimeStyleShort()).ToneMuted().SizeSmall(),
				).Gap(0),
			).DirectionRow().Gap(3).AlignCenter(),
		),
		CardBody(StyledText(Text(post.Text))),
		CardFooter(LikeButton(post, reader)),
	).SizeSmall()
}

// LikeButton likes the post, or takes the like back, through htmx: the
// server answers with the button as it now is, which replaces this one.
// Someone not signed in sees only the count.
func LikeButton(post Post, reader string) IsComponent {
	count := Text(strconv.Itoa(post.Likes))
	if reader == "" {
		return StyledText(Icon(LuHeart()), count).ToneMuted().SizeSmall()
	}
	button := Button(LuHeart(), VisuallyHidden(Text("Like")), count).VariantGhost().SizeSmall()
	if post.Liked {
		button = Button(LuHeart(), VisuallyHidden(Text("Take back your like")), count).VariantGhost().SizeSmall().PaletteRed()
	}
	return Htmx(button).Post(LikeRoute.Href(PostAddress{Number: post.Number})).Target(HtmxThis).Swap(HtmxSwapOuterHTML)
}

// likeFragment toggles the reader's like and answers with the button.
func likeFragment(fragment *Fragment) IsComponent {
	reader := sessions.Reader(fragment.Request())
	address, _ := LikeRoute.Address(fragment)
	post, found := feed.ToggleLike(address.Number, reader)
	if reader == "" || !found {
		return StyledText(Text("Sign in to like posts.")).ToneMuted().SizeSmall()
	}
	return LikeButton(post, reader)
}
