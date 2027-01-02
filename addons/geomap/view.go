package geomap

import (
	"encoding/json"
	"strconv"

	"github.com/raitucarp/gomix/addons/geomap/messages"
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
)

// defaultHeight is a map's height in CSS pixels until Height sets it.
const defaultHeight = 360

// ViewComponent is a map: the element MapLibre draws in, the description
// it draws from and the list of its places.
type ViewComponent struct {
	description description
	markers     []*MarkerComponent
	height      int
	label       *i18n.Phrase
	labelText   string
	// built is the figure once built, so styles given through Component
	// stay on it; a builder method called afterwards builds it again.
	built *element.HtmlElement
}

// View shows the map around centre at zoom, with markers.
func View(centre Position, zoom Zoom, markers ...*MarkerComponent) *ViewComponent {
	view := &ViewComponent{
		description: description{Style: DefaultStyle, Centre: centre, Zoom: zoom},
		height:      defaultHeight,
	}
	for _, marker := range markers {
		view.Marker(marker)
	}
	return view
}

// Marker adds a marker.
func (view *ViewComponent) Marker(marker *MarkerComponent) *ViewComponent {
	view.markers = append(view.markers, marker)
	view.built = nil
	view.description.Markers = append(view.description.Markers, markerDescription{
		Position: marker.position, Label: marker.label,
	})
	return view
}

// StyleAddress draws the map with the MapLibre style at address, which
// names its tiles, such as a tile provider's style.
func (view *ViewComponent) StyleAddress(address string) *ViewComponent {
	view.description.Style = address
	view.built = nil
	return view
}

// Height sets the map's height in CSS pixels; 360 unless set. The map is
// as wide as its container.
func (view *ViewComponent) Height(pixels int) *ViewComponent {
	view.height = pixels
	view.built = nil
	return view
}

// Label names the map's region, such as "Our shops"; "Map", in the page's
// language, unless set.
func (view *ViewComponent) Label(text string) *ViewComponent {
	view.labelText, view.label = text, nil
	view.built = nil
	return view
}

// LabelTranslation names the map's region with a phrase said in the
// page's language.
func (view *ViewComponent) LabelTranslation(phrase i18n.Phrase) *ViewComponent {
	view.labelText, view.label = "", &phrase
	view.built = nil
	return view
}

// Element returns the map's figure, built on the first call.
func (view *ViewComponent) Element() *element.HtmlElement {
	if view.built == nil {
		view.built = view.build()
	}
	return view.built
}

// build builds the map's figure.
func (view *ViewComponent) build() *element.HtmlElement {
	for index, marker := range view.markers {
		view.description.Markers[index].HasPopup = len(marker.popup) > 0
	}
	data, err := json.Marshal(view.description)
	if err != nil {
		panic("gomix map: " + err.Error())
	}
	canvas := element.Div().Element()
	canvas.AddAttributeBool(canvasAttribute)
	source := element.Script().Type("application/json").Content(string(data)).Element()
	source.AddAttributeBool(descriptionAttribute)

	figure := element.Figure(canvas, source).Element()
	if len(view.markers) > 0 {
		figure.Children(view.places())
	}
	figure.AddAttributeBool(mapAttribute)
	figure.AddAttribute("role", "region")
	switch {
	case view.labelText != "":
		figure.Aria("label", view.labelText)
	case view.label != nil:
		figure.AttributeTranslation("aria-label", *view.label)
	default:
		figure.AttributeTranslation("aria-label", messages.Messages.Map())
	}
	figure.AddAttribute("style", heightProperty+":"+strconv.Itoa(view.height)+"px")
	return figure
}

// places lists the markers with their popups, for screen readers and for
// pages without JavaScript; draw.js moves each popup's content into its
// popup.
func (view *ViewComponent) places() *element.HtmlElement {
	list := element.Ul().Element()
	list.AddAttributeBool(placesAttribute)
	for index, marker := range view.markers {
		name := element.Strong(element.Text(marker.label)).Element()
		place := element.Li(name).Element()
		place.AddAttribute(placeAttribute, strconv.Itoa(index))
		if len(marker.popup) > 0 {
			popup := element.Div().Element()
			popup.AddAttributeBool(popupAttribute)
			for _, child := range marker.popup {
				// A figure built again takes the content from the last one.
				content := child.Element()
				if node := content.GetNode(); node.Parent != nil {
					node.Parent.RemoveChild(node)
				}
				popup.Children(content)
			}
			place.Children(popup)
		}
		list.Children(place)
	}
	return list
}

// Component returns the map as a component, to style it.
func (view *ViewComponent) Component() *components.Comp {
	return &components.Comp{El: view.Element()}
}
