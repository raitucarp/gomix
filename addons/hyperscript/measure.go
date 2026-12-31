package hyperscript

import "strings"

// Measurement is a size or place of an element Measure reads.
type Measurement string

// The measurements of an element.
const (
	MeasureX             Measurement = "x"
	MeasureY             Measurement = "y"
	MeasureLeft          Measurement = "left"
	MeasureTop           Measurement = "top"
	MeasureRight         Measurement = "right"
	MeasureBottom        Measurement = "bottom"
	MeasureWidth         Measurement = "width"
	MeasureHeight        Measurement = "height"
	MeasureBounds        Measurement = "bounds"
	MeasureScrollLeft    Measurement = "scrollLeft"
	MeasureScrollTop     Measurement = "scrollTop"
	MeasureScrollLeftMax Measurement = "scrollLeftMax"
	MeasureScrollTopMax  Measurement = "scrollTopMax"
	MeasureScrollWidth   Measurement = "scrollWidth"
	MeasureScrollHeight  Measurement = "scrollHeight"
	MeasureScroll        Measurement = "scroll"
)

// Measure reads where target is and how big, and keeps every measurement
// as a property of It.
func Measure(target Expression) *MeasureCommand { return &MeasureCommand{target: target} }

// MeasureCommand measures an element.
type MeasureCommand struct {
	target       Expression
	measurements []Measurement
}

// Keeping also keeps these measurements in locals Measured reads.
func (measure *MeasureCommand) Keeping(measurements ...Measurement) *MeasureCommand {
	measure.measurements = measurements
	return measure
}

// HyperscriptCommand is the hyperscript that measures.
func (measure *MeasureCommand) HyperscriptCommand() string {
	if len(measure.measurements) == 0 {
		return "measure " + operand(measure.target)
	}
	names := make([]string, len(measure.measurements))
	for index, measurement := range measure.measurements {
		names[index] = string(measurement)
	}
	owner := operand(measure.target) + "'s"
	if owner == "me's" {
		owner = "my"
	}
	return "measure " + owner + " " + strings.Join(names, ", ")
}

// Measured is a measurement Measure kept with Keeping.
func Measured(measurement Measurement) Value { return plain(string(measurement)) }
