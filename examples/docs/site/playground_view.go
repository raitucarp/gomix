package site

import "strings"

// The attributes the playground script reads.
const (
	// playgroundAttribute marks a playground.
	playgroundAttribute = "data-playground"
	// playgroundStageAttribute marks the element whose first child is the
	// component being played with.
	playgroundStageAttribute = "data-playground-stage"
	// playgroundAxisAttribute names, on a select's wrapper, the attribute
	// the select sets.
	playgroundAxisAttribute = "data-playground-axis"
	// playgroundMethodAttribute names, on an option, the method it adds.
	playgroundMethodAttribute = "data-playground-method"
	// playgroundSourceAttribute holds the code the methods are added to.
	playgroundSourceAttribute = "data-playground-source"
)

// view renders the playground: the controls, the stage and the code.
func (play playground) view() *HtmlElement {
	controls := Div().Element().Style(playgroundControlsStyle...)
	for _, axis := range play.axes {
		controls.Children(play.control(axis))
	}
	stage := Div(play.render().Element()).Element().Style(playgroundStageStyle...)
	stage.AddAttributeBool(playgroundStageAttribute)
	root := Section(
		controls,
		stage,
		CodeListing(play.source),
		paletteSamples(),
	).Element().Style(playgroundStyle...)
	root.AddAttributeBool(playgroundAttribute)
	root.AddAttribute(playgroundSourceAttribute, play.source)
	return root
}

// control is the select of one axis, under its label. An axis that
// starts unset, such as the palette, which the component takes from the
// page, offers that as its first choice.
func (play playground) control(axis playgroundAxis) IsComponent {
	var options []IsComponent
	if axis.chosen == "" {
		options = append(options, NativeSelectOption("", Text("from the page")))
	}
	for _, choice := range axis.choices {
		option := NativeSelectOption(choice.value, Text(choice.value))
		option.Element().AddAttribute(playgroundMethodAttribute, choice.method)
		options = append(options, option)
	}
	identifier := "playground-" + strings.TrimPrefix(axis.attribute, "data-")
	selection := NativeSelect(options...).DefaultValue(axis.chosen).Id(identifier).SizeSm()
	selection.Element().AddAttribute(playgroundAxisAttribute, axis.attribute)
	return Div(
		Label(Text(axis.label)).For(identifier).Element().Style(playgroundLabelStyle...),
		selection,
	).Element().Style(playgroundControlStyle...)
}

// paletteSamples shows a dot of every palette, which also gives the page
// the colours of each, so a palette picked in the playground is styled.
func paletteSamples() *HtmlElement {
	row := Div().Element().Aria("hidden", "true").Element().Style(paletteSamplesStyle...)
	for _, palette := range palettes {
		dot := Span().Element().Style(paletteSampleStyle...)
		SetPalette(dot, palette)
		row.Children(dot)
	}
	return row
}

var (
	playgroundStyle         = []ApplyProp{Mb(10), Border(), BorderColor(TokenEdgeFaint), RoundedXl(), CssP(4), BgColor(TokenSurfaceSoft)}
	playgroundControlsStyle = []ApplyProp{CssFlex(), FlexWrap(), Gap(4), Mb(4)}
	playgroundControlStyle  = []ApplyProp{CssGrid(), Gap(1), MinW(32)}
	playgroundLabelStyle    = []ApplyProp{TextXs(), FontSemibold(), TextColor(TokenInkSoft), Uppercase(), TrackingWide()}
	playgroundStageStyle    = []ApplyProp{
		CssFlex(), ItemsCenter(), JustifyCenter(), MinH(40), Px(6), Py(10), Mb(4),
		Border(), BorderColor(TokenEdgeFaint), RoundedLg(), BgColor(TokenSurface), OverflowXAuto(),
	}
	paletteSamplesStyle = []ApplyProp{CssFlex(), Gap(1), Mt(3), JustifyEnd()}
	paletteSampleStyle  = []ApplyProp{W(2), H(2), RoundedFull(), BgColor(TokenPaletteFill)}
)
