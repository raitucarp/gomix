package gomix

// socialImage is the picture a link preview shows for a page.
type socialImage struct {
	address     string
	width       int
	height      int
	description string
	// showsTitle is whether the picture shows the page's title, as a
	// card does, so a preview in another language describes it with the
	// title in that language.
	showsTitle bool
}

// SocialImage is the picture link previews show for every page that has
// none of its own: its address on the site, its size in pixels, ideally
// 1200 by 630, and what it shows, for readers who cannot see it.
func SocialImage(address string, width int, height int, description string) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return WebScope, func(params ...any) {
			app.web.socialImage = &socialImage{address: address, width: width, height: height, description: description}
		}
	}
}

// PageSocialImage is the picture link previews show for one page, as
// SocialImage describes. Give it to PageAt.
func PageSocialImage(address string, width int, height int, description string) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return PageScope, func(params ...any) {
			if page, ok := pageOf(params); ok {
				page.socialImage = &socialImage{address: address, width: width, height: height, description: description}
			}
		}
	}
}
