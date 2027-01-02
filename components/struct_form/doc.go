// Package struct_form renders a form from a Go struct: a field for each
// exported field, with its label, hint, control and the browser's own
// checks, all read from the field's type and tags.
//
// The control follows the Go type: text for a string, a number for the
// integers and floats, a checkbox for a bool and a date for a time.Time.
// Tags name the field and add what the type cannot say:
//
//	type Signup struct {
//		Name  string `label:"Full name" required:"true" maxlength:"80"`
//		Email string `input:"email" required:"true" hint:"We never share it"`
//		Plan  string `options:"free,pro,team"`
//		Seats int    `min:"1" max:"50"`
//		Terms bool   `label:"I accept the terms" required:"true"`
//		Notes string `input:"textarea" form:"-"`
//	}
//
// The tags are form (the submitted name, or "-" to leave the field out),
// label, hint, placeholder, input (a Control: email, password, tel, url,
// search, time, datetime-local, month, week, textarea or select), options
// (the choices of a select, separated by commas), and the checks with
// their HTML names: required, minlength, maxlength, min, max and pattern.
//
// Labels, hints and choices that the page translates are set by pointing
// at the field, so a renamed field cannot leave them behind:
//
//	signup := Signup{}
//	struct_form.For(&signup).
//		Label(&signup.Name, words.FullName()).
//		Hint(&signup.Email, words.EmailHint()).
//		Action("/signup").
//		Render()
//
// where words is the app's own typed messages.
//
// On the server, Fill reads a submitted form back into the struct and
// Check repeats the browser's checks, so a form sent without them still
// gets its errors, in the page's language:
//
//	form := struct_form.For(&signup).Fill(request.PostForm)
//	if errors := form.Check(language); len(errors) > 0 {
//		return form.Errors(errors).Render()
//	}
//
// Errors takes FieldErrors from any validator, keyed by the submitted
// field names, and Describe lists every field's checks for one to read.
// Summary lists the answers for a review, and Show keeps a form split
// into steps to the fields of one step.
package struct_form

//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
