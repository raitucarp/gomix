package microblog

// Routes are the app's web parameters: the pages, and the fragments that
// publish, like and load older posts.
func Routes() []AppParam {
	return []AppParam{
		TitleTemplate("{title} | Ripple"),
		Layout(layout()),
		WebAddons(Use(), HtmxAddon()),
		PageAt(homePath, PageTitle("Home"), PageComponent(homePage)),
		PageAt(signUpPath, PageTitle("Join"), PageComponent(signUpPage)),
		PageAt(signInPath, PageTitle("Sign in"), PageComponent(signInPage)),
		PageAt(signOutPath, PageTitle("Sign out"), PageComponent(signOutPage)),
		PageAt(ProfileRoute.Path(), PageTitle("Profile"), PageComponent(profilePage)),
		FragmentAt(publishPath, FragmentComponent(publishFragment)),
		FragmentAt(LikeRoute.FragmentPath(), FragmentComponent(likeFragment)),
		FragmentAt(MoreRoute.FragmentPath(), FragmentComponent(moreFragment)),
	}
}
