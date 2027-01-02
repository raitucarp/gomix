package struct_form

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/i18n"
	"github.com/raitucarp/gomix/theme"
)

type contact struct {
	Phone string `input:"tel"`
}

type signup struct {
	contact
	Name     string    `label:"Full name" required:"true" minlength:"2" maxlength:"80" placeholder:"Ada Lovelace"`
	Email    string    `input:"email" required:"true" hint:"We never share it"`
	Plan     string    `options:"free, pro, team"`
	Seats    int       `min:"1" max:"50"`
	Budget   float64   `form:"budget"`
	Start    time.Time `min:"2027-01-01"`
	Terms    bool      `label:"I accept the terms" required:"true"`
	HomeURL  string    `input:"url"`
	Notes    string    `input:"textarea" maxlength:"500"`
	Internal string    `form:"-"`
	private  string
	Tags     []string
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

func TestDescribeReadsTypesAndTags(t *testing.T) {
	value := signup{}
	fields := For(&value).Describe()
	var names []string
	for _, field := range fields {
		names = append(names, field.Name+":"+string(field.Control))
	}
	want := "Phone:tel Name:text Email:email Plan:select Seats:number budget:number Start:date Terms:checkbox HomeURL:url Notes:textarea"
	if got := strings.Join(names, " "); got != want {
		t.Fatalf("fields %q, want %q", got, want)
	}
	name := fields[1]
	if !name.Required || name.MinimumLength != 2 || name.MaximumLength != 80 {
		t.Errorf("name checks not read: %+v", name)
	}
	if plan := fields[3]; strings.Join(plan.Options, "|") != "free|pro|team" {
		t.Errorf("options %v", plan.Options)
	}
	if seats := fields[4]; seats.Minimum != "1" || seats.Maximum != "50" {
		t.Errorf("seats bounds %+v", seats)
	}
}

func TestLabelsComeFromTagsOrFieldNames(t *testing.T) {
	for name, want := range map[string]string{
		"EmailAddress": "Email address", "HomeURL": "Home URL", "URLPath": "URL path", "Name": "Name",
	} {
		if got := words(name); got != want {
			t.Errorf("words(%q) = %q, want %q", name, got, want)
		}
	}
	value := signup{}
	html := For(&value).Render().Element().Render()
	assertHas(t, html, "Full name", "Home URL", "I accept the terms", "We never share it")
}

func TestRenderedFieldsCarryTheBrowsersChecks(t *testing.T) {
	value := signup{Name: "Ada", Seats: 3, Plan: "pro", Terms: true}
	html := For(&value).Action("/signup").Render().Element().Render()
	assertHas(t, html,
		`action="/signup"`, `method="post"`, `name="signup"`,
		`id="signup-Name"`, `for="signup-Name"`, `name="Name"`, `value="Ada"`,
		`minlength="2"`, `maxlength="80"`, `placeholder="Ada Lovelace"`, "required",
		`type="email"`, `type="tel"`, `type="url"`, `type="date"`, `min="2027-01-01"`,
		`type="number"`, `min="1"`, `max="50"`, `value="3"`, `step="any"`,
		`<select`, `value="pro"`, `<textarea`, `maxlength="500"`,
		`type="checkbox"`, `checked`, `type="submit"`, "Submit",
		`aria-describedby="signup-Email`,
	)
	assertLacks(t, html, `name="Internal"`, `name="private"`, `name="Tags"`)
}

func TestTranslatedLabelsHintsAndChoicesFollowTheField(t *testing.T) {
	value := signup{Plan: "team"}
	html := For(&value).
		Label(&value.Name, messages.Messages.Review()).
		Hint(&value.Seats, messages.Messages.Loading()).
		Choices(&value.Plan, ChoiceTranslation("team", messages.Messages.Week()), ChoiceText("solo", "Solo")).
		SubmitTranslation(messages.Messages.Finish()).
		Render().Element().Render()
	assertHas(t, html, "Review", "Loading", "Week", "Solo", "Finish", `value="solo"`)
	assertLacks(t, html, "Full name", `value="free"`)
}

func TestNameOfAndWrap(t *testing.T) {
	value := signup{}
	structForm := For(&value).Name("join").Action("/join")
	if name := structForm.NameOf(&value.Budget); name != "budget" {
		t.Errorf("NameOf = %q", name)
	}
	html := structForm.Wrap(Actions()).Element().Render()
	assertHas(t, html, `<form`, `name="join"`, `action="/join"`, `data-part="actions"`)
}

func TestAPointerOutsideTheStructPanics(t *testing.T) {
	value := signup{}
	other := signup{}
	defer func() {
		if recover() == nil {
			t.Error("a pointer to another struct's field did not panic")
		}
	}()
	For(&value).Label(&other.Name, messages.Messages.Review())
}

func TestTheFirstFieldIsFoundByItsTypeToo(t *testing.T) {
	value := signup{}
	// The embedded contact shares the struct's address with its Phone.
	html := For(&value).Label(&value.Phone, messages.Messages.Review()).Render().Element().Render()
	assertHas(t, html, "Review")
}

func TestFillReadsSubmittedValues(t *testing.T) {
	value := signup{Terms: true, Seats: 9}
	For(&value).Fill(url.Values{
		"Name": {" Ada "}, "Seats": {"12"}, "budget": {"2.5"}, "Start": {"2027-03-04"}, "Plan": {"pro"},
	})
	if value.Name != "Ada" || value.Seats != 12 || value.Budget != 2.5 || value.Plan != "pro" {
		t.Errorf("not filled: %+v", value)
	}
	if value.Start.Format(layoutDate) != "2027-03-04" {
		t.Errorf("date %v", value.Start)
	}
	if value.Terms {
		t.Error("an unticked checkbox stayed ticked")
	}
	For(&value).Fill(url.Values{"Seats": {"many"}})
	if value.Seats != 12 {
		t.Errorf("an unreadable number changed the field: %d", value.Seats)
	}
}

func TestCheckRepeatsTheBrowsersChecks(t *testing.T) {
	value := signup{Name: "A", Seats: 80, Start: time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)}
	errors := For(&value).Check(i18n.English)
	for name, want := range map[string]string{
		"Name":  "Full name must be at least 2 characters long",
		"Email": "Email is required",
		"Seats": "Seats must be at most 50",
		"Start": "Start must be at least 2027-01-01",
		"Terms": "I accept the terms is required",
	} {
		if got := errors[name].String(); got != want {
			t.Errorf("%s: %q, want %q", name, got, want)
		}
	}
	if len(errors) != 5 {
		t.Errorf("%d errors, want 5", len(errors))
	}
	value = signup{Name: "Ada", Email: "ada@example.com", Seats: 0, Terms: true}
	if errors := For(&value).Check(i18n.English); len(errors) != 1 || errors["Seats"].String() == "" {
		t.Errorf("want only the seats error, got %v", errors)
	}
}

func TestCheckNamesTheFieldInThePagesLanguage(t *testing.T) {
	value := signup{Name: "Ada", Terms: true, Seats: 1}
	errors := For(&value).Label(&value.Email, messages.Messages.Review()).Check(i18n.English)
	if got := errors["Email"].String(); got != "Review is required" {
		t.Errorf("got %q", got)
	}
}

func TestErrorsMarkTheirFieldsInvalid(t *testing.T) {
	value := signup{}
	html := For(&value).Errors(FieldErrors{"Email": messages.Messages.FieldRequired("Email")}).Render().Element().Render()
	assertHas(t, html, `aria-invalid="true"`, "Email is required", `id="signup-Email-error"`)
	if strings.Count(html, `aria-invalid="true"`) != 1 {
		t.Error("more than the one field is invalid")
	}
}

func TestShowSendsTheOtherFieldsHidden(t *testing.T) {
	value := signup{Name: "Ada", Terms: true}
	html := For(&value).Show(&value.Email).Fields().Render()
	assertHas(t, html, `type="email"`, `type="hidden" name="Name" value="Ada"`, `type="hidden" name="Terms" value="true"`)
	assertLacks(t, html, `type="checkbox"`, `id="signup-Name"`)
}

func TestShowReplacesAndHiddenFieldsSendsEverything(t *testing.T) {
	value := signup{Name: "Ada"}
	structForm := For(&value).Show(&value.Email).Show(&value.Name)
	html := structForm.Fields().Render()
	assertHas(t, html, `id="signup-Name"`, `type="hidden" name="Email"`)
	html = structForm.Show().Fields().Render()
	assertLacks(t, html, `type="hidden"`)
	html = structForm.HiddenFields().Render()
	assertHas(t, html, `type="hidden" name="Name" value="Ada"`, `type="hidden" name="Notes"`)
	assertLacks(t, html, `<textarea`, `<select`)
}

func TestSummaryWritesAnswersForAReader(t *testing.T) {
	value := signup{Name: "Ada", Seats: 3, Terms: true}
	html := For(&value).Show(&value.Name, &value.Email, &value.Seats, &value.Terms).Summary().Render()
	assertHas(t, html, "<dl", "<dt", "<dd", "Full name", "Ada", "Not provided", "Yes")
	assertLacks(t, html, "Home URL")
}

func TestRecipeCSSIsValid(t *testing.T) {
	css := strings.Join(recipe.CSS(theme.Default), "\n")
	assertHas(t, css, ".gomix-struct-form__fields", ".gomix-struct-form__summary")
}
