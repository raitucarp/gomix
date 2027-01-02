package component

import "time"

func init() {
	Register(ComponentPage{
		Name:        "DateInput",
		Summary:     "A field to type a date into, as the browser's date input or as day, month and year segments.",
		AlsoKnownAs: []string{"Date field", "Date input (Open UI)", "Segmented date input"},
		Examples: []Demonstration{
			Demonstrate("Native", nativeDateInput),
			Demonstrate("Segmented", segmentedDateInput),
			Demonstrate("Segment orders", dateInputOrders),
			Demonstrate("States", dateInputStates),
			Demonstrate("Variants", dateInputVariants),
			Demonstrate("Sizes", dateInputSizes),
		},
		Parts: []AnatomyPart{
			Anatomy("DateInput", "div", "Holds the label and the field."),
			Anatomy("Input", "input", "The browser's own date input, in native mode."),
			Anatomy("Segment", "span", "A day, month or year spin button, in segmented mode."),
			Anatomy("HiddenInput", "input", "Holds the ISO date that forms submit, in segmented mode."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Arrow Up, Arrow Down", "Steps the focused segment up or down, wrapping days and months."),
			Keystroke("Digits", "Types the focused segment, moving to the next one when it is full."),
			Keystroke("Arrow Left, Arrow Right", "Moves focus to the previous or next segment."),
			Keystroke("Home, End", "Sets the focused segment to its lowest or highest value."),
			Keystroke("Backspace, Delete", "Empties the focused segment."),
		},
		Accessibility: []string{
			"The native input brings the platform's own picker, keyboard, validation and localisation, and needs no script. Its date format, popup and messages follow the reader's browser, not the page's language; only its label and accessible name, which LabelTranslation and AccessibleNameTranslation say in the page's language, are gomix's.",
			"Segmented, every word follows the page's language: the segments' names and placeholders, their order and the separators, such as éééé. hh. nn. in Hungarian.",
			"Segments are spin buttons named Day, Month and Year, with aria-valuenow, aria-valuetext and limits; empty segments announce Empty.",
			"The segments form a group named by the label; forms receive an ISO 8601 date only once every segment is filled and the day exists.",
		},
	})
}

func nativeDateInput() IsComponent {
	return DateInput("birthday").
		Label("Birthday").
		Max(time.Date(2026, time.December, 31, 0, 0, 0, 0, time.UTC))
}

func segmentedDateInput() IsComponent {
	return DateInput("start-date").
		Label("Start date").
		Segmented().
		DefaultValue(time.Date(2026, time.March, 5, 0, 0, 0, 0, time.UTC))
}

func dateInputOrders() IsComponent {
	return Wrap(
		DateInput("order-united-states").Label("Month, day, year").OrderMonthDayYear(),
		DateInput("order-europe").Label("Day, month, year").OrderDayMonthYear().Separator("."),
		DateInput("order-iso").Label("Year, month, day").OrderYearMonthDay().Separator("-"),
	).Gap(6)
}

func dateInputStates() IsComponent {
	return Wrap(
		DateInput("state-required").Label("Required").Segmented().Required(),
		DateInput("state-invalid").Label("Invalid").Segmented().Invalid(),
		DateInput("state-read-only").Label("Read only").Segmented().ReadOnly().DefaultValue(time.Date(2026, time.March, 5, 0, 0, 0, 0, time.UTC)),
		DateInput("state-disabled").Label("Disabled").Segmented().Disabled(),
	).Gap(6)
}

func dateInputVariants() IsComponent {
	return Wrap(
		DateInput("variant-outline").Label("Outline").Segmented().VariantOutline(),
		DateInput("variant-subtle").Label("Subtle").Segmented().VariantSubtle(),
		DateInput("variant-flushed").Label("Flushed").Segmented().VariantFlushed(),
	).Gap(6)
}

func dateInputSizes() IsComponent {
	return Wrap(
		DateInput("size-extra-small").Label("Extra small").Segmented().SizeExtraSmall(),
		DateInput("size-small").Label("Small").Segmented().SizeSmall(),
		DateInput("size-medium").Label("Medium").Segmented().SizeMedium(),
		DateInput("size-large").Label("Large").Segmented().SizeLarge(),
	).AlignEnd().Gap(6)
}
