package site

import "strconv"

// illustrationDimming lowers a picture's brightness while the page is
// dark: the colour scheme script marks the root with the scheme in use,
// whether the reader picked it or their system did.
func illustrationDimming() ApplyProp {
	darkPage := SelectorParam("[" + ThemeColorSchemeAttribute + "=" + ThemeColorSchemeDark + "]")
	return In(darkPage, Brightness(darkBrightness))
}

// darkBrightness is how bright a picture is on a dark page, in percent.
const darkBrightness = 85

// illustration shows one picture of a sprite sheet: a 16:9 frame holding the
// whole sheet, scaled so one tile fills the frame and shifted to the tile.
// The sheet loads lazily, when the frame nears the viewport, and the
// picture is decorative, so it is hidden from assistive technology.
func illustration(tile illustrationTile) *HtmlElement {
	sheet := Img().
		Src("/" + illustrationsFolder + "/" + tile.Sheet + ".webp").
		Alt("").
		Loading(LoadingLazy).
		Element()
	sheet.AddAttribute("decoding", "async")
	sheet.AddAttribute("width", strconv.Itoa(illustrationSheetWidth))
	sheet.AddAttribute("height", strconv.Itoa(illustrationSheetHeight))
	sheet.Style(append(illustrationSheetStyle,
		WBy(Percent(float64(100*illustrations.Columns))),
		LeftBy(Percent(float64(-100*tile.Column))),
		TopBy(Percent(float64(-100*tile.Row))),
	)...)
	frame := Div(sheet).Element().Style(illustrationFrameStyle...)
	frame.Aria("hidden", "true")
	return frame
}

// The size every sheet is packed at, in pixels.
const (
	illustrationSheetWidth  = 1344
	illustrationSheetHeight = 756
)

// The sheets are transparent round each drawing, so a picture sits on
// whatever is behind it. In dark mode its light panels are dimmed a little,
// so they do not glare against the page.
var (
	illustrationFrameStyle = []ApplyProp{Relative(), WFull(), AspectVideo(), OverflowHidden()}
	illustrationSheetStyle = []ApplyProp{Absolute(), MaxWNone(), HAuto(), illustrationDimming()}
)
