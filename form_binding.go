package gomix

import (
	"net/http"

	"github.com/raitucarp/gomix/validation"
)

// BindForm reads the form a page's request posted into Form, a struct
// whose fields name their form field with a form tag, then checks it as
// a REST body is checked: by the fields' validate tags, then by Form's
// Validate method if they pass. It gives the form as read, to fill the
// page again, and what failed, or nil; the field component draws each
// failure under its control, in the page's language.
//
//	type SignUp struct {
//		Email    string `form:"email" validate:"required,email"`
//		Password string `form:"password" validate:"required,minimum-length=12"`
//	}
//
//	func signUpPage(page *Page) components.IsComponent {
//		var failures validation.Errors
//		if page.Request().Method == http.MethodPost {
//			var signUp SignUp
//			signUp, failures = BindForm[SignUp](page)
//			if failures == nil {
//				// create the account, then leave the page
//			}
//		}
//		return signUpForm(failures)
//	}
//
// A form that cannot be read at all, such as one too large, fails with
// validation.Unreadable for the field named "", as does a Validate error
// that names no field: a Validate method for pages returns
// validation.Errors.
func BindForm[Form any](from requested) (Form, validation.Errors) {
	var form Form
	request := from.Request()
	if request.Body != nil {
		request.Body = http.MaxBytesReader(nil, request.Body, bodyLimit)
	}
	unreadable, problem := readForm(request, &form)
	if problem != nil {
		return form, validation.Errors{validation.Unreadable("")}
	}
	failures, err := checkBody(&form, unreadable)
	if err != nil {
		return form, validation.Errors{validation.Unreadable("")}
	}
	return form, failures
}
