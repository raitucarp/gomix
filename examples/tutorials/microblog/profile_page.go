package microblog

import "net/http"

// profilePage shows someone's posts and, to a signed-in reader, a button
// to follow them or stop. Following is a post to this page, answered with
// a redirect back to it.
func profilePage(page *Page) IsComponent {
	reader := sessions.Reader(page.Request())
	address, _ := ProfileRoute.Address(page)
	account, found := directory.Account(address.Handle)
	if !found {
		page.Response().WriteHeader(http.StatusNotFound)
		return Stack(siteHeader(reader), Heading(Text("No one has that handle")).Size2xl()).Gap(6)
	}
	if page.Request().Method == http.MethodPost && reader != "" && reader != account.Handle {
		feed.ToggleFollow(reader, account.Handle)
		return seeOther(page, ProfileRoute.Href(address))
	}
	own := func(author string) bool { return author == account.Handle }
	posts, more := feed.Page(reader, own, 0, pageSize)
	return Stack(
		siteHeader(reader),
		Stack(
			Stack(
				Avatar(account.Name).SizeLarge().PaletteTeal(),
				Stack(Heading(Text(account.Name)).SizeXl(), StyledText(Text("@"+account.Handle)).ToneMuted()).Gap(1),
			).DirectionRow().Gap(4).AlignCenter(),
			If(reader != "" && reader != account.Handle, followForm(reader, account)),
		).DirectionRow().JustifyBetween().AlignCenter(),
		Timeline(TimelinePosts(posts, more, account.Handle, reader)),
	).Gap(6)
}

// followForm follows the account, or stops following it.
func followForm(reader string, account Account) IsComponent {
	label, button := "Follow", Button(LuUserPlus(), Text("Follow")).TypeSubmit().PaletteTeal()
	if feed.Follows(reader, account.Handle) {
		label = "Following"
		button = Button(LuUserCheck(), Text(label)).TypeSubmit().VariantOutline()
	}
	return Form(button).Action(ProfileRoute.Href(ProfileAddress{Handle: account.Handle})).MethodPost()
}
