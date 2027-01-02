package validation

import (
	"errors"
	"testing"
	"time"

	"github.com/raitucarp/gomix/i18n"
)

type address struct {
	City string `json:"city" validate:"required"`
}

type signUp struct {
	Name     string   `form:"name" validate:"required,maximum-length=5"`
	Email    string   `form:"email" validate:"required,email"`
	Site     string   `form:"site" validate:"web-address"`
	Password string   `form:"password" validate:"required,minimum-length=4"`
	Confirm  string   `form:"confirm" validate:"same-as=Password"`
	Age      int      `form:"age" validate:"minimum=13,maximum=120"`
	Score    float64  `json:"score" validate:"maximum=9.5"`
	Plan     string   `form:"plan" validate:"one-of=free team"`
	Handle   string   `form:"handle" validate:"pattern=[a-z]{2,8}"`
	Tags     []string `form:"tags" validate:"maximum-length=2"`
	Accept   bool     `form:"accept" validate:"required"`
	Nickname *string  `form:"nickname" validate:"minimum-length=2"`
	Home     address  `json:"home"`
	Joined   time.Time
	Ignored  string `validate:"-"`
}

func valid() signUp {
	return signUp{
		Name: "Ada", Email: "ada@example.com", Site: "https://example.com", Password: "secret",
		Confirm: "secret", Age: 36, Score: 9, Plan: "team", Handle: "ada", Tags: []string{"go"},
		Accept: true, Home: address{City: "London"},
	}
}

func TestAValidStructPasses(t *testing.T) {
	value := valid()
	if failures := Check(value); failures != nil {
		t.Errorf("a valid struct failed: %v", failures)
	}
	if failures := Check(&value); failures.Err() != nil {
		t.Errorf("a pointer to a valid struct failed: %v", failures)
	}
	if Check(nil) != nil || Check((*signUp)(nil)) != nil || Check(3) != nil {
		t.Error("nothing to check failed")
	}
}

func TestEachRuleFailsWithItsMessage(t *testing.T) {
	short := "a"
	for _, test := range []struct {
		field   string
		rule    Rule
		change  func(*signUp)
		message string
	}{
		{"name", RuleRequired, func(value *signUp) { value.Name = "   " }, "This field is required."},
		{"name", RuleMaximumLength, func(value *signUp) { value.Name = "Ada Lovelace" }, "Maximum length: 5."},
		{"email", RuleEmail, func(value *signUp) { value.Email = "Ada <ada@example.com>" }, "Enter a valid email address."},
		{"site", RuleWebAddress, func(value *signUp) { value.Site = "ftp://example.com" }, "Enter a valid web address."},
		{"password", RuleMinimumLength, func(value *signUp) { value.Password, value.Confirm = "abc", "abc" }, "Minimum length: 4."},
		{"confirm", RuleSameAs, func(value *signUp) { value.Confirm = "secrets" }, "The values do not match."},
		{"age", RuleMinimum, func(value *signUp) { value.Age = 12 }, "Minimum value: 13."},
		{"age", RuleMaximum, func(value *signUp) { value.Age = 121 }, "Maximum value: 120."},
		{"score", RuleMaximum, func(value *signUp) { value.Score = 9.75 }, "Maximum value: 9.5."},
		{"plan", RuleOneOf, func(value *signUp) { value.Plan = "business" }, "Choose one of the options given."},
		{"handle", RulePattern, func(value *signUp) { value.Handle = "ada!" }, "Match the format asked for."},
		{"tags", RuleMaximumLength, func(value *signUp) { value.Tags = []string{"a", "b", "c"} }, "Maximum number of items: 2."},
		{"accept", RuleRequired, func(value *signUp) { value.Accept = false }, "This field is required."},
		{"nickname", RuleMinimumLength, func(value *signUp) { value.Nickname = &short }, "Minimum length: 2."},
		{"home.city", RuleRequired, func(value *signUp) { value.Home.City = "" }, "This field is required."},
	} {
		value := valid()
		test.change(&value)
		failures := Check(value)
		failure, found := failures.For(test.field)
		if len(failures) != 1 || !found || failure.Rule != test.rule || failure.Message.String() != test.message {
			t.Errorf("%s: got %v", test.rule, failures)
		}
	}
}

func TestAnEmptyFieldPassesAllButRequired(t *testing.T) {
	value := valid()
	value.Site, value.Age, value.Plan, value.Handle, value.Confirm, value.Score = "", 0, "", "", "", 0
	value.Password = ""
	failures := Check(value)
	if len(failures) != 1 || failures[0].Field != "password" {
		t.Errorf("empty fields failed: %v", failures)
	}
}

func TestMessagesSpeakEveryLanguageOfTheCatalog(t *testing.T) {
	catalog := Messages.Catalog()
	if languages := catalog.Languages(); len(languages) != 40 {
		t.Errorf("the catalog speaks %d languages", len(languages))
	}
	for _, language := range catalog.Languages() {
		if missing := catalog.Missing(language); len(missing) > 0 {
			t.Errorf("%s lacks %v", language, missing)
		}
	}
	if said := Messages.MinimumLength(3).In(i18n.Indonesian); said != "Panjang minimum: 3." {
		t.Errorf("Indonesian said %q", said)
	}
}

func TestErrorsAreErrors(t *testing.T) {
	var none Errors
	if none.Err() != nil {
		t.Error("no failures made an error")
	}
	failures := Errors{Fail("leaving", Messages.Invalid()), Unreadable("age")}
	var asErrors Errors
	if !errors.As(failures.Err(), &asErrors) || failures.Error() != "leaving: Enter a valid value.; age: Enter a valid value." {
		t.Errorf("the errors read %q", failures.Error())
	}
	if failures[0].Rule != RuleCustom || failures[1].Rule != RuleInvalid {
		t.Errorf("the rules are %s and %s", failures[0].Rule, failures[1].Rule)
	}
}

func TestMistakenTagsPanic(t *testing.T) {
	type unknownRule struct {
		Name string `validate:"shiny"`
	}
	type lengthOfNumber struct {
		Age int `validate:"minimum-length=2"`
	}
	type minimumOfText struct {
		Name string `validate:"minimum=2"`
	}
	type sameAsNothing struct {
		Confirm string `validate:"same-as=Password"`
	}
	type brokenPattern struct {
		Handle string `validate:"pattern=[a-"`
	}
	for name, value := range map[string]any{
		"unknown rule": unknownRule{}, "length of a number": lengthOfNumber{},
		"minimum of text": minimumOfText{}, "same as nothing": sameAsNothing{}, "broken pattern": brokenPattern{},
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s was taken", name)
				}
			}()
			Check(value)
		}()
	}
}

func TestAPatternMayHoldCommas(t *testing.T) {
	type code struct {
		Code string `validate:"required,pattern=[0-9]{2,3}"`
	}
	if failures := Check(code{Code: "123"}); failures != nil {
		t.Errorf("a matching code failed: %v", failures)
	}
	if failures := Check(code{Code: "1234"}); len(failures) != 1 {
		t.Errorf("a long code passed: %v", failures)
	}
}
