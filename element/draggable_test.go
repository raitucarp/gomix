package element

import (
	"strings"
	"testing"
)

func TestDraggableWritesTrueOrFalse(t *testing.T) {
	for _, test := range []struct {
		element *HtmlElement
		want    string
	}{
		{Div().Element().Draggable(), `draggable="true"`},
		{Img().Element().NotDraggable(), `draggable="false"`},
		{Div().Element().Draggable().NotDraggable(), `draggable="false"`},
		{Img().Element().NotDraggable().Draggable(), `draggable="true"`},
	} {
		got := test.element.Render()
		if !strings.Contains(got, test.want) {
			t.Errorf("%s lacks %s", got, test.want)
		}
		if strings.Count(got, "draggable") != 1 {
			t.Errorf("%s writes draggable more than once", got)
		}
	}
}
