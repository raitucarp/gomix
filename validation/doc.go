// Package validation checks a struct by the rules its fields' validate
// tags name, and says what is wrong in every language gomix ships:
//
//	type SignUp struct {
//		Name     string `form:"name" validate:"required,maximum-length=60"`
//		Email    string `form:"email" validate:"required,email"`
//		Password string `form:"password" validate:"required,minimum-length=12"`
//		Confirm  string `form:"confirm" validate:"same-as=Password"`
//		Age      int    `form:"age" validate:"minimum=13"`
//		Plan     string `form:"plan" validate:"one-of=free team business"`
//	}
//
//	errors := validation.Check(signUp)
//
// A field's error is named as the field is sent: by its form tag, else its
// json tag, else its Go name, with a nested struct's fields named
// parent.child. Each FieldError's Message is an i18n.Phrase, which a page
// says in its own language and a REST problem in the language the client
// accepts. A field left empty passes every rule but required.
//
// gomix reads forms and REST bodies through Check before their Validate
// method runs, and the field component draws a FieldError under its
// control.
package validation

//go:generate go run github.com/raitucarp/gomix/cmd/gomix messages -folder catalog
