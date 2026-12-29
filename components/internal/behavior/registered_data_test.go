package behavior

import (
	"testing"

	"github.com/raitucarp/gomix/element"
)

func TestRegisteredDataAttachesItsObjectWithOptions(t *testing.T) {
	root, option := element.Div().Element(), element.Div().Element()
	RegisteredData("gomixExample").Attach(root, map[string]any{"multiple": true})
	RegisteredBinding("option").Apply(option)

	assertAttributes(t, root, map[string]string{"x-data": `gomixExample({"multiple":true})`})
	assertAttributes(t, option, map[string]string{"x-bind": "option"})
}
