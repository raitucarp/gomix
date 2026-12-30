package addon

// motionTile is a labelled block the motion examples move.
func motionTile(label string) *BoxRootComponent {
	return Box(Text(label)).Style(
		Px(4), Py(5), RoundedLg(), TextSm(), FontMedium(), TextCenter(),
		BgColor(TokenSurfaceCard), Border(), BorderColor(TokenEdge),
	)
}

// motionPanel is a tall labelled block a backdrop paints behind.
func motionPanel(label string) *BoxRootComponent {
	return Box(Text(label)).Style(
		CssFlex(), ItemsCenter(), JustifyCenter(), H(32), Px(4), RoundedLg(), FontSemibold(), TextCenter(),
		Border(), BorderColor(TokenEdge), OverflowHidden(),
	)
}

func motionEntrances() IsComponent {
	return SimpleGrid(
		Motion(motionTile("Fade")).EntranceFade().Repeat(),
		Motion(motionTile("Rise")).EntranceRise().Repeat(),
		Motion(motionTile("Drop")).EntranceDrop().Repeat(),
		Motion(motionTile("Slide from start")).EntranceSlideFromStart().Repeat(),
		Motion(motionTile("Slide from end")).EntranceSlideFromEnd().Repeat(),
		Motion(motionTile("Zoom")).EntranceZoom().Repeat(),
		Motion(motionTile("Blur")).EntranceBlur().Repeat(),
		Motion(motionTile("Flip")).EntranceFlip().Repeat(),
		Motion(motionTile("Pop")).EntrancePop().Repeat(),
	).MinChildWidth(Rem(9)).Gap(3)
}

func motionStagger() IsComponent {
	return Motion(SimpleGrid(
		motionTile("Plan"), motionTile("Design"), motionTile("Build"),
		motionTile("Test"), motionTile("Ship"), motionTile("Listen"),
	).MinChildWidth(Rem(8)).Gap(3)).EntranceRise().Stagger(120).Repeat()
}

func motionTiming() IsComponent {
	return Motion(motionTile("Waits half a second, then fades in over two")).
		EntranceFade().Delay(500).Duration(2000).Repeat()
}

func motionHovers() IsComponent {
	return SimpleGrid(
		Motion(motionTile("Lift")).HoverLift(),
		Motion(motionTile("Grow")).HoverGrow(),
		Motion(motionTile("Glow")).HoverGlow(),
		Motion(motionTile("Tilt")).HoverTilt(),
		Motion(motionTile("Shine")).HoverShine(),
	).MinChildWidth(Rem(8)).Gap(3)
}

func motionAmbient() IsComponent {
	return SimpleGrid(
		Box(Motion(Icon(LuFeather()).SizeLg()).AmbientFloat(), Text("Float")).Style(motionAmbientTileStyle...),
		Box(Motion(Icon(LuHeart()).SizeLg()).AmbientPulse(), Text("Pulse")).Style(motionAmbientTileStyle...),
		Box(Motion(Icon(LuLoaderCircle()).SizeLg()).AmbientSpin(), Text("Spin")).Style(motionAmbientTileStyle...),
		Box(Motion(Icon(LuSun()).SizeLg()).AmbientBreathe(), Text("Breathe")).Style(motionAmbientTileStyle...),
		Box(Motion(Icon(LuBell()).SizeLg()).AmbientSway(), Text("Sway")).Style(motionAmbientTileStyle...),
	).MinChildWidth(Rem(7)).Gap(3)
}

// motionAmbientTileStyle sets an icon above its label.
var motionAmbientTileStyle = []ApplyProp{
	CssFlex(), FlexCol(), ItemsCenter(), Gap(3), Px(4), Py(5), RoundedLg(), TextSm(), FontMedium(),
	TextColor(TokenPaletteInk), BgColor(TokenSurfaceCard), Border(), BorderColor(TokenEdge),
}

func motionBackdrops() IsComponent {
	return SimpleGrid(
		Motion(motionPanel("Aurora")).BackdropAurora(),
		Motion(motionPanel("Mesh")).BackdropMesh(),
		Motion(motionPanel("Spotlight: move the pointer")).BackdropSpotlight(),
		Motion(motionPanel("Dots")).BackdropDots(),
		Motion(motionPanel("Grid")).BackdropGrid(),
	).MinChildWidth(Rem(12)).Gap(3)
}

func motionText() IsComponent {
	return Box(
		Motion(Heading(Text("Build the web in Go")).Size3xl()).TextGradient(),
		Motion(Heading(Text("Rendered on the server")).Size3xl()).TextShimmer(),
	)
}

func motionBlends() IsComponent {
	return SimpleGrid(
		Motion(motionPanel("Lagoon")).BackdropMesh().BlendLagoon(),
		Motion(motionPanel("Sunset")).BackdropMesh().BlendSunset(),
		Motion(motionPanel("Forest")).BackdropMesh().BlendForest(),
	).MinChildWidth(Rem(10)).Gap(3)
}
