package site

import (
	"github.com/raitucarp/gomix/element"
	"strings"
)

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
	// playgroundMethodAttribute names, on an option, the method it adds,
	// and playgroundArgumentsAttribute the arguments it calls it with,
	// when it takes any.
	playgroundMethodAttribute    = "data-playground-method"
	playgroundArgumentsAttribute = "data-playground-arguments"
	// playgroundSourceAttribute holds the code the methods are added to.
	playgroundSourceAttribute = "data-playground-source"
	// playgroundRenderedAttribute marks a playground whose choices swap
	// in a version of the component rendered ahead, each in a template
	// whose playgroundCombinationAttribute holds the values that make it.
	playgroundRenderedAttribute    = "data-playground-rendered"
	playgroundCombinationAttribute = "data-playground-combination"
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
		Div(stage).Element().Style(playgroundFrameStyle...),
		CodeListing(play.source),
		paletteSamples(),
	).Element().Style(playgroundStyle...)
	if len(play.combinations) > 0 {
		root.AddAttributeBool(playgroundRenderedAttribute)
		for _, combination := range play.combinations {
			version := Template(combination.component.Element()).Element()
			version.AddAttribute(playgroundCombinationAttribute, combination.key)
			root.Children(version)
		}
	}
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
		options = append(options, NativeSelectOption("", Translation(axis.unset)))
	}
	for _, choice := range axis.choices {
		option := NativeSelectOption(choice.value, Text(choice.value))
		option.Element().AddAttribute(playgroundMethodAttribute, choice.method)
		if choice.arguments != "" {
			option.Element().AddAttribute(playgroundArgumentsAttribute, choice.arguments)
		}
		options = append(options, option)
	}
	identifier := "playground-" + strings.TrimPrefix(axis.attribute, "data-")
	selection := NativeSelect(options...).DefaultValue(axis.chosen).Id(element.ElementIdentifier(identifier)).SizeSm()
	selection.Element().AddAttribute(playgroundAxisAttribute, axis.attribute)
	return Div(
		Label(Text(axis.label)).For(element.ElementIdentifier(identifier)).Element().Style(playgroundLabelStyle...),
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
	// playgroundFrameStyle is the box the component is shown in, and what
	// a component that pins itself to its container, such as an indicator,
	// pins to.
	playgroundFrameStyle = []ApplyProp{
		Relative(), CssFlex(), ItemsCenter(), MinH(40), Px(6), Py(10), Mb(4),
		Border(), BorderColor(TokenEdgeFaint), RoundedLg(), BgColor(TokenSurface),
	}
	// playgroundStageStyle holds the component in normal flow, as on a
	// page: a block component fills the width and an inline one sits in the
	// middle. It scrolls a wide component sideways, and is not positioned,
	// so it does not clip what pins to the frame. Its padding, taken back
	// by a negative margin, leaves room above and below for what pokes a
	// little past the component, such as a badge or a focus ring.
	playgroundStageStyle = []ApplyProp{WFull(), MinW(0), TextCenter(), DirectChildren(TextStart()), OverflowXAuto(), OverflowYHidden(), Py(3), NegMy(3)}
	paletteSamplesStyle  = []ApplyProp{CssFlex(), Gap(1), Mt(3), JustifyEnd()}
	paletteSampleStyle   = []ApplyProp{W(2), H(2), RoundedFull(), BgColor(TokenPaletteFill)}
)
