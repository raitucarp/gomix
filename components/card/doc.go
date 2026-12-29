// Package card renders a box of content about one subject, such as a
// product, a person or a setting: Chakra UI's Card and Open UI's Card.
//
// A card stacks a header (title and description), a body and a footer,
// optionally after a media part such as an image. Horizontal lays the
// media beside the rest.
//
//	Card(
//		CardHeader(
//			CardTitle(Text("Team plan")),
//			CardDescription(Text("For up to ten people.")),
//		),
//		CardBody(Text("Shared projects, roles and single sign-on.")),
//		CardFooter(Button(Text("Upgrade"))),
//	).VariantElevated().SizeLarge()
package card

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
