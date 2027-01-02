package component

import "net/url"

func init() {
	Register(ComponentPage{
		Name:        "Wizard",
		Summary:     "A struct form split into steps, with a review before it is sent, that needs no JavaScript.",
		AlsoKnownAs: []string{"Multi-step form", "Form wizard", "Stepper form"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicWizard),
			Demonstrate("A step that fails its checks", failedWizardStep),
			Demonstrate("The review", wizardReview),
		},
		Parts: []AnatomyPart{
			Anatomy("Form", "form", "The struct form's own form element, posted on every step."),
			Anatomy("Steps", "ol", "The progress through the steps, with the review last and the current step marked."),
			Anatomy("fieldset", "fieldset", "The current step's fields, named by the step's title."),
			Anatomy("review", "div", "A summary of each step's answers, with a button that returns to the step."),
			Anatomy("buttons", "div", "Back, and Next or Submit on the review."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Enter", "Presses Next, the default button, from any field."),
			Keystroke("Tab", "Moves through the fields and then the buttons."),
		},
		Accessibility: []string{
			"Every step is a plain form post: the page carries the other steps' answers as hidden inputs, so the server rebuilds the whole state from each post.",
			"The steps are the Steps component, an ordered list with the current step marked aria-current=step.",
			"Each step's fields sit in a fieldset whose legend is the step's title.",
			"Back, the review's edit buttons and the review itself skip the browser's checks; Next and Submit keep them, and the server checks again in the page's language.",
		},
	})
}

// Delivery is the struct the wizard examples split into steps.
type Delivery struct {
	Name   string `required:"true"`
	Email  string `input:"email" required:"true"`
	Street string `required:"true"`
	City   string `required:"true"`
	Notes  string `input:"textarea" hint:"Where to leave the parcel, if no one is in."`
}

func basicWizard() IsComponent {
	delivery := Delivery{}
	return Wizard(
		For(&delivery).Name("delivery").Action("/checkout"),
		WizardStepText("Contact", &delivery.Name, &delivery.Email),
		WizardStepText("Shipping", &delivery.Street, &delivery.City, &delivery.Notes),
	).Render()
}

func failedWizardStep() IsComponent {
	delivery := Delivery{Name: "Ada Lovelace"}
	checkout := Wizard(
		For(&delivery).Name("delivery-checked").Action("/checkout"),
		WizardStepText("Contact", &delivery.Name, &delivery.Email),
		WizardStepText("Shipping", &delivery.Street, &delivery.City, &delivery.Notes),
	)
	checkout.Read(url.Values{"wizard-step": {"0"}, "wizard-action": {"next"}}, LanguageEnglish)
	return checkout.Render()
}

func wizardReview() IsComponent {
	delivery := Delivery{Name: "Ada Lovelace", Email: "ada@example.com", Street: "12 Quay Street", City: "Bristol"}
	checkout := Wizard(
		For(&delivery).Name("delivery-review").Action("/checkout"),
		WizardStepText("Contact", &delivery.Name, &delivery.Email),
		WizardStepText("Shipping", &delivery.Street, &delivery.City, &delivery.Notes),
	)
	checkout.Read(url.Values{"wizard-step": {"1"}, "wizard-action": {"next"}}, LanguageEnglish)
	return checkout.Render()
}
