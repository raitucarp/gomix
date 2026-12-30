package component

import "time"

func init() {
	Register(ComponentPage{
		Name:        "DatePicker",
		Summary:     "Date inputs with a button that opens a calendar, to type or pick a date or a range.",
		AlsoKnownAs: []string{"Date range picker", "Date picker dialog (WAI-ARIA)", "Datepicker"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicDatePicker),
			Demonstrate("Range with presets", rangeDatePicker),
			Demonstrate("Unavailable days and locale", restrictedDatePicker),
			Demonstrate("Variants", datePickerVariants),
			Demonstrate("Sizes", datePickerSizes),
		},
		Parts: []AnatomyPart{
			Anatomy("DatePicker", "div", "Holds the label, the inputs, the popover and the hidden input that submits the value."),
			Anatomy("Control", "div", "The segmented date input, or a range's start and end inputs, and the button opening the calendar."),
			Anatomy("Content", "div", "A popover dialog holding the presets and a Calendar."),
			Anatomy("DatePickerPreset", "button", "A date or range offered beside the calendar, such as This weekend."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Tab", "Moves between the segments' fields and the calendar button."),
			Keystroke("Enter, Space on the button", "Opens the calendar, focusing the chosen day or today."),
			Keystroke("Arrows, Page Up, Page Down", "Move through the days, as in Calendar."),
			Keystroke("Enter, Space on a day", "Chooses the day; the calendar closes once the date or range is complete."),
			Keystroke("Escape", "Closes the calendar and returns focus to the button."),
		},
		Accessibility: []string{
			"The inputs are segmented DateInputs named by the label, such as Stay, start date; the button reports aria-haspopup dialog and opens the popover natively with popovertarget.",
			"The calendar sits in a popover with role dialog, which closes when the user clicks outside it or presses Escape.",
			"Typing a full date shows it in the calendar, and picking a day fills the inputs; forms receive one value named after the picker: a date, or a range as an ISO 8601 interval.",
		},
	})
}

func basicDatePicker() IsComponent {
	return DatePicker("departure").
		Label("Departure").
		DefaultValue(time.Date(2026, time.March, 12, 0, 0, 0, 0, time.UTC))
}

func rangeDatePicker() IsComponent {
	return DatePicker("stay").
		Label("Stay").
		Range().
		Today(time.Date(2026, time.March, 2, 0, 0, 0, 0, time.UTC)).
		Presets(
			DatePickerPreset{Label: "This weekend", Start: time.Date(2026, time.March, 7, 0, 0, 0, 0, time.UTC), End: time.Date(2026, time.March, 8, 0, 0, 0, 0, time.UTC)},
			DatePickerPreset{Label: "Next week", Start: time.Date(2026, time.March, 9, 0, 0, 0, 0, time.UTC), End: time.Date(2026, time.March, 15, 0, 0, 0, 0, time.UTC)},
			DatePickerPreset{Label: "All of April", Start: time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC), End: time.Date(2026, time.April, 30, 0, 0, 0, 0, time.UTC)},
		)
}

func restrictedDatePicker() IsComponent {
	return DatePicker("termin").
		Label("Termin").
		Locale(CalendarGerman).
		OrderDayMonthYear().
		Today(time.Date(2026, time.March, 2, 0, 0, 0, 0, time.UTC)).
		Min(time.Date(2026, time.March, 2, 0, 0, 0, 0, time.UTC)).
		DisabledWeekdays(time.Saturday, time.Sunday)
}

func datePickerVariants() IsComponent {
	return Div(
		DatePicker("picker-outline").Label("Outline").VariantOutline(),
		DatePicker("picker-subtle").Label("Subtle").VariantSubtle(),
		DatePicker("picker-flushed").Label("Flushed").VariantFlushed(),
	).Element().Style(CssFlex(), FlexWrap(), Gap(6))
}

func datePickerSizes() IsComponent {
	return Div(
		DatePicker("picker-small").Label("Small").SizeSmall(),
		DatePicker("picker-medium").Label("Medium").SizeMedium(),
		DatePicker("picker-large").Label("Large").SizeLarge(),
	).Element().Style(CssFlex(), FlexWrap(), ItemsEnd(), Gap(6))
}
