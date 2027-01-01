package splitter

import (
	"embed"
	"encoding/json"
	"github.com/raitucarp/gomix/components/internal/behavior"
)

//go:embed scripts
var scripts embed.FS

func init() { behavior.RegisterScripts("splitter", scripts) }

// dataName names an Alpine data object defined in scripts/<name>.js.
type dataName string

// bindingName names a bind object of a data object, applied with x-bind.
type bindingName string

const (
	splitterData dataName = "gomixSplitter"
	// resizeTriggerBinding is gomixSplitter's binding for a resize trigger.
	resizeTriggerBinding bindingName = "resizeTrigger"
)

// behaviourOptions is the options object gomixSplitter takes.
type behaviourOptions struct {
	Orientation behavior.Orientation `json:"orientation"`
	Step        int                  `json:"step"`
}

// with is the x-data value that creates the data object with options.
func (name dataName) with(options any) string {
	encoded, err := json.Marshal(options)
	if err != nil {
		panic(err)
	}
	return string(name) + "(" + string(encoded) + ")"
}
