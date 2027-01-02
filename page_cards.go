package gomix

import "strings"

// PictureFormat is how a drawn picture is stored: its media type and the
// extension its address ends in.
type PictureFormat struct {
	mediaType string
	extension string
}

// The formats a page card is stored in. JPEG keeps a card with a picture
// small; PNG keeps flat colours and text sharp.
var (
	PictureJpeg = PictureFormat{"image/jpeg", ".jpg"}
	PicturePng  = PictureFormat{"image/png", ".png"}
)

// PageCard is what a page's preview picture shows: the page's address,
// title and description, and the site's name.
type PageCard struct {
	Path        LocationPath
	Title       string
	Description string
	SiteName    string
}

// PageCardSettings describe the preview pictures PageCards draws: the
// folder they are served from, their size in pixels, ideally 1200 by 630,
// their format, and how one is drawn.
type PageCardSettings struct {
	Folder LocationPath
	Width  int
	Height int
	Format PictureFormat
	Draw   func(PageCard) ([]byte, error)
}

// PageCards draws a preview picture for every page search engines may
// show and that has none of its own, as for a card with the page's title,
// and serves it from the folder, at the page's path: /cards/guides/themes.jpg.
// A static build writes them all.
func PageCards(settings PageCardSettings) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return WebScope, func(params ...any) {
			app.web.pageCards = &settings
		}
	}
}

// describeForSearch gives a resolved page what the app knows about the
// site: its address, name and languages, and a preview picture when the
// page has none, a card of its own or the app's.
func (app *Application) describeForSearch(page *Page) {
	page.siteAddress = app.web.siteAddress
	page.languages = app.siteLanguages()
	page.siteName = app.name
	if page.socialImage == nil {
		page.socialImage = app.pageCard(page)
	}
	if page.socialImage == nil {
		page.socialImage = app.web.socialImage
	}
}

// pageCard adds the file of a page's card and returns its picture, or nil
// when the app draws no cards or the page cannot have one: a page kept
// out of results, or one whose path holds variables.
func (app *Application) pageCard(page *Page) *socialImage {
	settings := app.web.pageCards
	if settings == nil || !page.indexed() || strings.Contains(string(page.path), "{") {
		return nil
	}
	name := strings.Trim(publishedPath(string(page.path)), "/")
	if name == "" {
		name = "home"
	}
	address := LocationPath(strings.TrimSuffix(string(settings.Folder), "/") + "/" + name + settings.Format.extension)
	card := PageCard{Path: page.path, Title: page.plainTitle, Description: page.description, SiteName: app.name}
	app.web.files = append(app.web.files, generatedFile{address, settings.Format.mediaType, func() ([]byte, error) {
		return settings.Draw(card)
	}})
	return &socialImage{address: string(address), width: settings.Width, height: settings.Height, description: page.plainTitle, showsTitle: true}
}
