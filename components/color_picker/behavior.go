package color_picker

import (
	"embed"
	"github.com/raitucarp/gomix/components/internal/behavior"
)

//go:embed scripts
var scripts embed.FS

func init() { behavior.RegisterScripts("color-picker", scripts) }

// colorPickerData is the data object of scripts/gomixColorPicker.js.
const colorPickerData behavior.ScriptData = "gomixColorPicker"

// Its bind objects, one per part.
const (
	nativeInputBinding       behavior.ScriptBinding = "nativeInput"
	triggerBinding           behavior.ScriptBinding = "trigger"
	triggerSwatchBinding     behavior.ScriptBinding = "triggerSwatch"
	valueTextBinding         behavior.ScriptBinding = "valueText"
	contentBinding           behavior.ScriptBinding = "content"
	areaBinding              behavior.ScriptBinding = "area"
	areaThumbBinding         behavior.ScriptBinding = "areaThumb"
	channelSliderBinding     behavior.ScriptBinding = "channelSlider"
	channelTrackBinding      behavior.ScriptBinding = "channelTrack"
	channelThumbBinding      behavior.ScriptBinding = "channelThumb"
	channelGroupBinding      behavior.ScriptBinding = "channelGroup"
	channelFieldBinding      behavior.ScriptBinding = "channelField"
	channelInputBinding      behavior.ScriptBinding = "channelInput"
	formatSelectBinding      behavior.ScriptBinding = "formatSelect"
	eyeDropperTriggerBinding behavior.ScriptBinding = "eyeDropperTrigger"
	swatchTriggerBinding     behavior.ScriptBinding = "swatchTrigger"
)

// options is the options object gomixColorPicker takes.
type options struct {
	Value  string `json:"value"`
	Format Format `json:"format"`
	Alpha  bool   `json:"alpha"`
}

// areaValueMessage is what gomixColorPicker says the area's thumb holds.
const areaValueMessage behavior.ScriptMessage = "saturation-and-brightness-value"
