package wizard

import (
	"net/url"
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/components/struct_form"
	"github.com/raitucarp/gomix/i18n"
	"github.com/raitucarp/gomix/theme"
)

type order struct {
	Name   string `required:"true"`
	Email  string `input:"email" required:"true"`
	Street string `required:"true"`
	City   string
	Gift   bool
}

func checkout(value *order) *RootComponent[order] {
	return New(
		struct_form.For(value).Action("/checkout"),
		StepText("Contact", &value.Name, &value.Email),
		StepTranslation(messages.Messages.Week(), &value.Street, &value.City),
	)
}

func assertHas(t *testing.T, html string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(html, want) {
			t.Errorf("lacks %s", want)
		}
	}
}

func assertLacks(t *testing.T, html string, unwanted ...string) {
	t.Helper()
	for _, text := range unwanted {
		if strings.Contains(html, text) {
			t.Errorf("has %s", text)
		}
	}
}

func post(step string, pressed action, answers map[string]string) url.Values {
	values := url.Values{"wizard-step": {step}, "wizard-action": {string(pressed)}}
	for name, answer := range answers {
		values.Set(name, answer)
	}
	return values
}

func TestFirstStepShowsItsFieldsAndCarriesTheRest(t *testing.T) {
	value := order{Street: "Main Street"}
	html := checkout(&value).Render().Element().Render()
	assertHas(t, html,
		`action="/checkout"`, `method="post"`, "<fieldset", "<legend", "Contact", "Step 1 of 2",
		`name="Name"`, `type="email"`, `type="hidden" name="Street" value="Main Street"`,
		`name="wizard-step" value="0"`, `name="wizard-action"`, `value="next"`, "Next",
		`data-current`, "Review",
	)
	assertLacks(t, html, `value="back"`, "<dl")
}

func TestEnterGoesOnNotBack(t *testing.T) {
	value := order{}
	wizard := checkout(&value)
	wizard.current = 1
	html := wizard.Render().Element().Render()
	first := strings.Index(html, `name="wizard-action"`)
	if first < 0 || !strings.HasPrefix(html[first:], `name="wizard-action" value="next"`) {
		t.Errorf("the first submit button does not go on")
	}
	assertHas(t, html, `tabindex="-1"`, `aria-hidden="true"`, `data-part="default"`, `value="back"`, "formnovalidate")
}

func TestNextStaysOnAStepThatFailsItsChecks(t *testing.T) {
	value := order{}
	wizard := checkout(&value).Read(post("0", actionNext, map[string]string{"Name": "Ada"}), i18n.English)
	if wizard.Current() != 0 {
		t.Fatalf("moved to step %d", wizard.Current())
	}
	html := wizard.Render().Element().Render()
	assertHas(t, html, "Email is required", `aria-invalid="true"`, `value="Ada"`)
	assertLacks(t, html, "Street is required")
}

func TestNextBackAndEditMoveBetweenSteps(t *testing.T) {
	value := order{}
	wizard := checkout(&value).Read(post("0", actionNext, map[string]string{"Name": "Ada", "Email": "ada@example.com"}), i18n.English)
	if wizard.Current() != 1 || value.Email != "ada@example.com" {
		t.Fatalf("next: step %d, %+v", wizard.Current(), value)
	}
	wizard = checkout(&value).Read(post("1", actionBack, nil), i18n.English)
	if wizard.Current() != 0 {
		t.Errorf("back: step %d", wizard.Current())
	}
	wizard = checkout(&value).Read(post("2", editStep(1), nil), i18n.English)
	if wizard.Current() != 1 {
		t.Errorf("edit: step %d", wizard.Current())
	}
	wizard = checkout(&value).Read(post("9", "", nil), i18n.English)
	if wizard.Current() != 2 {
		t.Errorf("an out-of-range step was not kept in range: %d", wizard.Current())
	}
}

func TestReviewSummarisesEveryStepWithEditButtons(t *testing.T) {
	value := order{Name: "Ada", Email: "ada@example.com", Street: "Main Street", Gift: true}
	wizard := checkout(&value).Read(post("1", actionNext, map[string]string{
		"Name": "Ada", "Email": "ada@example.com", "Street": "Main Street", "Gift": "true",
	}), i18n.English)
	if !wizard.Reviewing() {
		t.Fatalf("not reviewing: step %d", wizard.Current())
	}
	html := wizard.Render().Element().Render()
	assertHas(t, html,
		"<h2", "<h3", "<dl", "ada@example.com", "Not provided",
		`value="edit-0"`, "Edit Contact", `value="edit-1"`, "Edit Week",
		`type="hidden" name="Gift" value="true"`, `value="submit"`, "Submit",
	)
	assertLacks(t, html, `type="email"`, "<fieldset")
}

func TestSubmitFinishesOrReturnsToTheFirstFailingStep(t *testing.T) {
	value := order{}
	wizard := checkout(&value).Read(post("2", actionSubmit, map[string]string{"Name": "Ada", "Email": "ada@example.com"}), i18n.English)
	if wizard.Finished() || wizard.Current() != 1 {
		t.Fatalf("finished %v at step %d", wizard.Finished(), wizard.Current())
	}
	assertHas(t, wizard.Render().Element().Render(), "Street is required")

	wizard = checkout(&value).Read(post("2", actionSubmit, map[string]string{
		"Name": "Ada", "Email": "ada@example.com", "Street": "Main Street",
	}), i18n.English)
	if !wizard.Finished() {
		t.Error("a complete wizard did not finish")
	}
}

func TestNameKeepsTheWizardsInputsApart(t *testing.T) {
	value := order{}
	html := checkout(&value).Name("checkout").Render().Element().Render()
	assertHas(t, html, `name="checkout-step"`, `name="checkout-action"`)
}

func TestRecipeCSSIsValid(t *testing.T) {
	css := strings.Join(recipe.CSS(theme.Default), "\n")
	assertHas(t, css, ".gomix-wizard__default", ".gomix-wizard__section")
}
