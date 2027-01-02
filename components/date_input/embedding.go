package dateinput

import "github.com/raitucarp/gomix/i18n"

// AccessibleName names the field for assistive technology when no Label
// is shown, such as "Start date" in a range.
func (input *RootComponent) AccessibleName(text string) *RootComponent {
	input.accessibleName = textWording(text)
	input.update()
	return input
}

// AccessibleNameTranslation names the field for assistive technology when
// no Label is shown, said in the page's language.
func (input *RootComponent) AccessibleNameTranslation(phrase i18n.Phrase) *RootComponent {
	input.accessibleName = phraseWording(phrase)
	input.update()
	return input
}

// Unsubmitted leaves the date out of forms, for components such as a date
// picker that hold a date input and submit the date themselves.
func (input *RootComponent) Unsubmitted() *RootComponent {
	input.submitted = false
	input.update()
	return input
}
