package site

// forward is an arrow that points the way text runs: right, or left in a
// language written right to left, such as Arabic.
func forward(arrow IsComponent) *IconRootComponent {
	icon := Icon(arrow)
	icon.Element().Style(Rtl(ScaleX(-100)))
	return icon
}
