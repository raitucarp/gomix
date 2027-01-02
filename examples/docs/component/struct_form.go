package component

import (
	"net/url"
	"time"
)

func init() {
	Register(ComponentPage{
		Name:        "StructForm",
		Summary:     "A form rendered from a Go struct: a field for each exported field, with its label, hint, control and checks read from its type and tags.",
		AlsoKnownAs: []string{"Form builder", "Schema form", "Auto form"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicStructForm),
			Demonstrate("Choices and labels set in Go", structFormChoices),
			Demonstrate("Filled and checked on the server", checkedStructForm),
			Demonstrate("A summary for review", structFormSummary),
			Demonstrate("Buttons of your own", structFormButtons),
		},
		Parts: []AnatomyPart{
			Anatomy("Form", "form", "The form, with its name, action and method; post unless Method says otherwise."),
			Anatomy("fields", "div", "A Field for each shown field of the struct, with the hidden fields after them."),
			Anatomy("field", "div", "The field's label, its control, its hint and its error."),
			Anatomy("Actions", "div", "A row of buttons; Render adds one with a submit button."),
			Anatomy("summary", "dl", "Summary's list of every answer, with empty ones written as not provided."),
		},
		Accessibility: []string{
			"Every control has a label tied to it, and its hint and error are tied to it with aria-describedby.",
			"The checks are the browser's own (required, minlength, maxlength, min, max and pattern), and Check repeats them on the server in the page's language.",
			"A field with an error is marked aria-invalid, and its message is shown beside it.",
			"The control follows the Go type: text for a string, a number for the integers and floats, a checkbox for a bool and a date for a time.Time.",
		},
	})
}

// Signup is the struct the struct form examples render.
type Signup struct {
	Name  string    `label:"Full name" required:"true" maxlength:"80"`
	Email string    `input:"email" required:"true" hint:"We never share it."`
	Plan  string    `options:"free,pro,team"`
	Seats int       `min:"1" max:"50"`
	Start time.Time `label:"Start date"`
	Terms bool      `label:"I accept the terms" required:"true"`
}

func basicStructForm() IsComponent {
	return For(&Signup{}).Name("signup").Action("/signup").Render()
}

func structFormChoices() IsComponent {
	signup := Signup{Seats: 5}
	return For(&signup).Name("signup-choices").
		Choices(&signup.Plan,
			ChoiceText("free", "Free, for one person"),
			ChoiceText("pro", "Pro, for a small team"),
			ChoiceText("team", "Team, with single sign-on"),
		).
		SubmitText("Create the account").
		Render()
}

func checkedStructForm() IsComponent {
	form := For(&Signup{}).Name("signup-checked").NoValidate().Fill(url.Values{
		"Name":  {"Ada Lovelace"},
		"Seats": {"80"},
	})
	return form.Errors(form.Check(LanguageEnglish)).Render()
}

func structFormSummary() IsComponent {
	signup := Signup{
		Name:  "Ada Lovelace",
		Email: "ada@example.com",
		Plan:  "pro",
		Seats: 3,
		Start: time.Date(2027, time.February, 1, 0, 0, 0, 0, time.UTC),
		Terms: true,
	}
	return For(&signup).Name("signup-summary").Summary()
}

func structFormButtons() IsComponent {
	form := For(&Signup{}).Name("signup-buttons").Action("/signup")
	return form.Wrap(
		form.Fields(),
		Actions(
			Button(Text("Create the account")).TypeSubmit().VariantSolid(),
			Button(Text("Save as a draft")).TypeSubmit().VariantOutline(),
		),
	)
}
