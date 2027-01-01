package site

import (
	"bytes"
	"image"
	"strings"
	"sync"

	"golang.org/x/image/webp"
)

// pageCardsFolder is where each page's preview card is served.
const pageCardsFolder LocationPath = "/cards/"

// siteHost is the site's address as a card signs it.
var siteHost = strings.TrimPrefix(siteAddress, "https://")

// pageCards draws each page a preview card: its section, title and
// summary beside its picture.
func pageCards() AppParam {
	style := SocialCardStandard()
	return PageCards(PageCardSettings{
		Folder: pageCardsFolder,
		Width:  style.Width,
		Height: style.Height,
		Format: PictureJpeg,
		Draw: func(page PageCard) ([]byte, error) {
			return SocialCardJpeg(SocialCardContent{
				Eyebrow:     sectionTitleOf(page.Path),
				Title:       page.Title,
				Description: page.Description,
				SiteName:    siteName,
				Address:     siteHost,
				Picture:     pagePicture(page.Path),
			}, style)
		},
	})
}

// sectionTitleOf names the section a page sits in, or "" for a page in
// none, such as the home page.
func sectionTitleOf(path LocationPath) string {
	for _, section := range sections {
		if strings.HasPrefix(string(path)+"/", string(section.Path)) {
			return section.Title.String()
		}
	}
	return ""
}

// pagePicture is the light picture of a page, cut from its sheet, or nil
// when the page has none.
func pagePicture(path LocationPath) image.Image {
	tile, found := illustrationOf(path)
	if !found {
		return nil
	}
	sheet, err := illustrationSheet(tile.Sheet)
	if err != nil || illustrations.Columns == 0 || illustrations.Rows == 0 {
		return nil
	}
	bounds := sheet.Bounds()
	width, height := bounds.Dx()/illustrations.Columns, bounds.Dy()/illustrations.Rows
	left, top := bounds.Min.X+tile.Column*width, bounds.Min.Y+tile.Row*height
	cut, ok := sheet.(interface {
		SubImage(image.Rectangle) image.Image
	})
	if !ok {
		return nil
	}
	return cut.SubImage(image.Rect(left, top, left+width, top+height))
}

// illustrationSheets are the sheets read so far, each read once.
var illustrationSheets sync.Map

// illustrationSheet reads a light sheet from public/illustrations.
func illustrationSheet(name string) (image.Image, error) {
	read, _ := illustrationSheets.LoadOrStore(name, sync.OnceValues(func() (image.Image, error) {
		data, err := public.ReadFile("public/" + illustrationsFolder + "/" + name + ".webp")
		if err != nil {
			return nil, err
		}
		return webp.Decode(bytes.NewReader(data))
	}))
	return read.(func() (image.Image, error))()
}
