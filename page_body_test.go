package gomix

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/utility"
	"github.com/raitucarp/gomix/element"
)

func TestAPageTakesItsLayoutsBodyAsItsOwn(t *testing.T) {
	layout := components.Component(element.Body(element.Element(utility.Slot())))
	layout.Element().Class("harbour")
	theLayout := components.ApplyLayout(components.Component(utility.Slot()), layout)
	theLayout = components.ApplyLayout(theLayout, components.Component(element.P(element.Text("harbour times"))))
	page := element.Html(element.Head(), pageBody(theLayout)).Render()
	for _, tag := range []string{"<html", "<head", "<body"} {
		if count := strings.Count(page, tag); count != 1 {
			t.Errorf("the page writes %s %d times: %s", tag, count, page)
		}
	}
	if !strings.Contains(page, `<body class="harbour"><p>harbour times</p></body>`) {
		t.Errorf("the body lost its class or content: %s", page)
	}
}

func TestALayoutWithoutABodyGoesInANewOne(t *testing.T) {
	page := element.Html(pageBody(components.Component(element.P(element.Text("harbour times"))))).Render()
	if !strings.Contains(page, "<body><p>harbour times</p></body>") {
		t.Errorf("the layout is not in a body: %s", page)
	}
}
