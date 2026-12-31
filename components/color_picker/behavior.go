package color_picker

import "embed"

//go:embed scripts
var scripts embed.FS

func init() { RegisterScripts("color-picker", scripts) }

// colorPickerData is the data object of scripts/gomixColorPicker.js.
const colorPickerData ScriptData = "gomixColorPicker"

// Its bind objects, one per part.
const (
	nativeInputBinding       ScriptBinding = "nativeInput"
	triggerBinding           ScriptBinding = "trigger"
	triggerSwatchBinding     ScriptBinding = "triggerSwatch"
	valueTextBinding         ScriptBinding = "valueText"
	contentBinding           ScriptBinding = "content"
	areaBinding              ScriptBinding = "area"
	areaThumbBinding         ScriptBinding = "areaThumb"
	channelSliderBinding     ScriptBinding = "channelSlider"
	channelTrackBinding      ScriptBinding = "channelTrack"
	channelThumbBinding      ScriptBinding = "channelThumb"
	channelGroupBinding      ScriptBinding = "channelGroup"
	channelFieldBinding      ScriptBinding = "channelField"
	channelInputBinding      ScriptBinding = "channelInput"
	formatSelectBinding      ScriptBinding = "formatSelect"
	eyeDropperTriggerBinding ScriptBinding = "eyeDropperTrigger"
	swatchTriggerBinding     ScriptBinding = "swatchTrigger"
)

// options is the options object gomixColorPicker takes.
type options struct {
	Value  string `json:"value"`
	Format Format `json:"format"`
	Alpha  bool   `json:"alpha"`
}

// areaValueMessage is what gomixColorPicker says the area's thumb holds.
const areaValueMessage ScriptMessage = "saturation-and-brightness-value"
