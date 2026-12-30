package site

import "strconv"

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

var (
	// illustrationFrameStyle is the colour of the sheets' own background,
	// so the frame matches the picture while it loads.
	illustrationFrameStyle = []ApplyProp{Relative(), WFull(), AspectVideo(), OverflowHidden(), BgColor(Hex("F4F7FA"))}
	illustrationSheetStyle = []ApplyProp{Absolute(), MaxWNone(), HAuto()}
)
