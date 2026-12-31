package analytics

import (
	"encoding/json"

	"github.com/raitucarp/gomix/element"
)

// pageSettings are the settings analytics.js reads, by their names there.
type pageSettings struct {
	Cookie            string `json:"cookie"`
	LifetimeInDays    int    `json:"lifetimeInDays"`
	RespectDoNotTrack bool   `json:"respectDoNotTrack,omitempty"`
	DryRun            bool   `json:"dryRun,omitempty"`
}

// tagsOf are the tags a page holds for its settings: the settings
// analytics.js reads, then one inert tag per provider, in the order
// given.
func tagsOf(chosen configuration) []*element.HtmlElement {
	written, _ := json.Marshal(pageSettings{
		Cookie:            ConsentCookie,
		LifetimeInDays:    ConsentLifetime,
		RespectDoNotTrack: chosen.respectDoNotTrack,
		DryRun:            chosen.dryRun,
	})
	settings := element.Script().Type(settingsScriptType).Content(string(written)).Element()
	settings.AddAttributeBool(settingsAttribute)
	tags := []*element.HtmlElement{settings}
	for _, provider := range chosen.providers {
		tags = append(tags, provider.tag())
	}
	return tags
}

// headTag is a tag in the head of every page.
type headTag struct{ element *element.HtmlElement }

func (tag headTag) InsideHead()                   {}
func (tag headTag) Element() *element.HtmlElement { return tag.element }

// headTagsOf are tagsOf, for the head of every page.
func headTagsOf(chosen configuration) []element.IsHeadElement {
	var tags []element.IsHeadElement
	for _, tag := range tagsOf(chosen) {
		tags = append(tags, headTag{tag})
	}
	return tags
}
