package site

// sourceAddress is where gomix's source lives.
const sourceAddress = "https://github.com/raitucarp/gomix"

// sourceLink links to gomix's source.
func sourceLink() IsComponent {
	return IconButton("gomix on GitHub", Icon(LuGithub())).VariantGhost().AsLink(sourceAddress)
}
