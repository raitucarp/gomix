package site

// sourceAddress is where gomix's source lives.
const sourceAddress = "https://github.com/raitucarp/gomix"

// sourceLink links to gomix's source.
func sourceLink() IsComponent {
	return IconButton("", Icon(LuGithub())).LabelTranslation(SiteMessages.GomixOnGitHub()).VariantGhost().AsLink(sourceAddress)
}
