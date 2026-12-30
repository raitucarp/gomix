package site

import (
	"slices"
	"strconv"
)

// illustration shows one picture of a sprite sheet: a 16:9 frame holding the
// whole sheet, scaled so one tile fills the frame and shifted to the tile.
// A sheet with a dark redraw shows the light picture on a light page and the
// dark one on a dark page; the hidden one is never downloaded, since each
// sheet loads lazily, when its frame nears the viewport. A sheet without one
// is dimmed a little on a dark page instead. The picture is decorative, so
// it is hidden from assistive technology.
func illustration(tile illustrationTile) *HtmlElement {
	frame := Div().Element().Style(illustrationFrameStyle...)
	frame.Aria("hidden", "true")
	if !slices.Contains(illustrations.Dark, tile.Sheet) {
		return frame.Children(sheetImage(tile.Sheet, tile, In(darkPage(), Brightness(darkBrightness))))
	}
	return frame.Children(
		sheetImage(tile.Sheet, tile, In(darkPage(), Hidden())),
		sheetImage(tile.Sheet+illustrations.DarkSuffix, tile, Hidden(), In(darkPage(), Block())),
	)
}

// sheetImage is the image of the sheet named name, placed so tile fills the
// frame.
func sheetImage(name string, tile illustrationTile, styles ...ApplyProp) *HtmlElement {
	sheet := Img().
		Src("/" + illustrationsFolder + "/" + name + ".webp").
		Alt("").
		Loading(LoadingLazy).
		Element()
	sheet.AddAttribute("decoding", "async")
	sheet.AddAttribute("width", strconv.Itoa(illustrationSheetWidth))
	sheet.AddAttribute("height", strconv.Itoa(illustrationSheetHeight))
	return sheet.Style(append(append([]ApplyProp{}, illustrationSheetStyle...), append(styles,
		WBy(Percent(float64(100*illustrations.Columns))),
		LeftBy(Percent(float64(-100*tile.Column))),
		TopBy(Percent(float64(-100*tile.Row))),
	)...)...)
}

// darkPage matches the page while it is dark: the colour scheme script marks
// the root with the scheme in use, whether the reader picked it or their
// system did.
func darkPage() ApplyProp {
	return SelectorParam("[" + ThemeColorSchemeAttribute + "=" + ThemeColorSchemeDark + "]")
}

// darkBrightness is how bright a light picture is on a dark page, in
// percent, when its sheet has no dark redraw.
const darkBrightness = 85

// The size every sheet is packed at, in pixels.
const (
	illustrationSheetWidth  = 1344
	illustrationSheetHeight = 756
)

// The sheets are transparent round each drawing, so a picture sits on
// whatever is behind it.
var (
	illustrationFrameStyle = []ApplyProp{Relative(), WFull(), AspectVideo(), OverflowHidden()}
	illustrationSheetStyle = []ApplyProp{Absolute(), MaxWNone(), HAuto()}
)
