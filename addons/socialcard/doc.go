// Package socialcard draws the picture a link preview shows for a page: a
// card with the page's section, title and description, the site's name
// and address, and a picture of the page beside them. The text is set in
// the Go fonts, so a card looks the same on every machine that builds it.
//
// Draw one for each page of a gomix app with gomix.PageCards:
//
//	PageCards(PageCardSettings{
//		Folder: "/cards/", Width: 1200, Height: 630, Format: PictureJpeg,
//		Draw: func(page PageCard) ([]byte, error) {
//			return SocialCardJpeg(SocialCardContent{Title: page.Title, Description: page.Description}, SocialCardStandard())
//		},
//	})
//
//gomix:alias SocialCard
package socialcard
