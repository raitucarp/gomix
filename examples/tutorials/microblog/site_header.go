package microblog

// siteHeader is the app's name and, for the reader, a way in or out:
// links to join or sign in, or their name and a button that signs out.
func siteHeader(reader string) IsComponent {
	brand := Stack(Icon(LuWaves()), Link(Text("Ripple")).Href(homePath).VariantPlain().Component().FontBold().TextLg()).DirectionRow().Gap(2).AlignCenter()
	var actions IsComponent = Stack(
		Link(Text("Sign in")).Href(signInPath),
		Button(Text("Join")).AsLink(signUpPath).PaletteTeal().SizeSmall(),
	).DirectionRow().Gap(4).AlignCenter()
	if account, found := directory.Account(reader); found {
		actions = Stack(
			Link(Text(account.Name)).Href(ProfileRoute.Href(ProfileAddress{Handle: account.Handle})),
			Form(Button(Text("Sign out")).TypeSubmit().VariantOutline().SizeSmall()).Action(signOutPath).MethodPost(),
		).DirectionRow().Gap(4).AlignCenter()
	}
	return Box(Stack(brand, actions).DirectionRow().JustifyBetween().AlignCenter()).AsHeader()
}
