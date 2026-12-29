package behavior

import (
	"testing"

	"github.com/raitucarp/gomix/element"
)

func TestAttachDataAndBinding(t *testing.T) {
	root, trigger := element.Div().Element(), element.Button().Element()
	AttachData(root, "gomixExample", map[string]any{"value": "a"})
	AttachBinding(trigger, "trigger")
	assertAttributes(t, root, map[string]string{"x-data": `gomixExample({"value":"a"})`})
	assertAttributes(t, trigger, map[string]string{"x-bind": "trigger"})
}
