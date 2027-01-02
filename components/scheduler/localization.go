package scheduler

import (
	"encoding/json"
	"strconv"
	"time"

	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
	"golang.org/x/net/html"
)

// schedulerLocalizer renders a scheduler again in the language of the
// page, with its weekday and month names and first day of the week.
const schedulerLocalizer element.Localizer = "scheduler"

func init() {
	element.RegisterLocalizer(schedulerLocalizer, localize)
}

// localization is what a scheduler is rendered again from. Its events'
// details are not here: they are taken from the first rendering.
type localization struct {
	Identifier string            `json:"identifier"`
	View       View              `json:"view"`
	Date       time.Time         `json:"date"`
	Today      time.Time         `json:"today"`
	Location   string            `json:"location"`
	FirstDay   *time.Weekday     `json:"firstDayOfWeek,omitempty"`
	Events     []savedEvent      `json:"events,omitempty"`
	Links      map[string]string `json:"links,omitempty"`
}

// savedEvent is an event as the localizer renders it again.
type savedEvent struct {
	Title    string     `json:"title"`
	Start    time.Time  `json:"start"`
	End      time.Time  `json:"end"`
	AllDay   bool       `json:"allDay,omitempty"`
	Palette  ui.Palette `json:"palette,omitempty"`
	Address  string     `json:"address,omitempty"`
	Detailed bool       `json:"detailed,omitempty"`
}

// followLanguage attaches the localizer with what to render the
// scheduler from, or takes it away once the page's language is known.
func (scheduler *RootComponent) followLanguage() {
	if scheduler.language != "" {
		schedulerLocalizer.Detach(scheduler.element)
		return
	}
	saved := localization{
		Identifier: scheduler.identifier,
		View:       scheduler.view,
		Date:       scheduler.date,
		Today:      scheduler.today,
		Location:   scheduler.date.Location().String(),
		FirstDay:   scheduler.firstDay,
	}
	for _, event := range scheduler.events {
		saved.Events = append(saved.Events, savedEvent{
			Title: event.title, Start: event.start, End: event.end, AllDay: event.allDay,
			Palette: event.palette, Address: event.address, Detailed: len(event.children) > 0 || event.detailed,
		})
	}
	if scheduler.links != nil {
		saved.Links = scheduler.links.byKey
	}
	state, _ := json.Marshal(saved)
	schedulerLocalizer.Attach(scheduler.element, string(state))
}

// localize renders the scheduler target in language: it builds it again
// from state, moves each event's details from the first rendering into
// the new one, and puts the new parts under target.
func localize(target *element.HtmlElement, language i18n.Language, state string) {
	var saved localization
	if err := json.Unmarshal([]byte(state), &saved); err != nil {
		return
	}
	location, err := time.LoadLocation(saved.Location)
	if err != nil {
		location = saved.Date.Location()
	}
	scheduler := &RootComponent{
		element:    target,
		identifier: saved.Identifier,
		view:       saved.View,
		date:       startOfDay(saved.Date, location),
		today:      startOfDay(saved.Today, location),
		firstDay:   saved.FirstDay,
		links:      &links{byKey: saved.Links},
		language:   language,
	}
	if saved.Links == nil {
		scheduler.links = nil
	}
	for _, event := range saved.Events {
		scheduler.events = append(scheduler.events, &EventComponent{
			title: event.Title, start: event.Start.In(location), end: event.End.In(location), allDay: event.AllDay,
			palette: event.Palette, address: event.Address, detailed: event.Detailed,
		})
	}
	details := eventDetails(target.GetNode())
	scheduler.update()
	for index, placeholder := range eventDetails(target.GetNode()) {
		rendered, found := details[index]
		if !found {
			continue
		}
		for rendered.FirstChild != nil {
			child := rendered.FirstChild
			rendered.RemoveChild(child)
			placeholder.AppendChild(child)
		}
	}
}

// eventDetails finds the details of events under root by the events'
// indexes: the first of each.
func eventDetails(root *html.Node) map[int]*html.Node {
	found := map[int]*html.Node{}
	var walk func(node *html.Node)
	walk = func(node *html.Node) {
		if node.Type == html.ElementNode {
			for _, attribute := range node.Attr {
				if attribute.Key != eventAttribute {
					continue
				}
				if index, err := strconv.Atoi(attribute.Val); err == nil {
					if _, seen := found[index]; !seen {
						found[index] = node
					}
				}
			}
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(root)
	return found
}
