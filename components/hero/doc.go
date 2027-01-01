// Package hero renders the top of a landing page: what the product is, in
// one sentence, and what a visitor can do next.
//
// It holds an eyebrow, a title, a description, actions and, beside or
// under them, a picture or a demo. LayoutCentered centers the text;
// LayoutSplit sets the media beside it on wide screens and under it on
// narrow ones.
//
//	Hero(
//		HeroEyebrow(Text("Plan your week")),
//		HeroTitle(Text("Every task in one calm place")),
//		HeroDescription(Text("Tidewater gathers your tasks, notes and deadlines into one list.")),
//		HeroActions(Button(Text("Start for free")), Button(Text("See the features")).VariantOutline()),
//		HeroMedia(Image().Src("/screenshot.png").Alt("The task list")),
//	).LayoutSplit()
package hero

//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
