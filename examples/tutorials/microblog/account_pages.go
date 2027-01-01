package microblog

import (
	"errors"
	"net/http"
)

// signUpPage opens an account. A good one is signed in at once and sent
// to the timeline; a refused one comes back with its problems.
func signUpPage(page *Page) IsComponent {
	draft := AccountDraft{}
	if page.Request().Method == http.MethodPost {
		draft = readSignUp(page.Request())
		if draft.Valid() {
			_, err := directory.Register(draft.Handle, draft.Name, draft.password)
			if err == nil {
				sessions.Start(page.Response(), draft.Handle)
				return seeOther(page, homePath)
			}
			if errors.Is(err, errHandleTaken) {
				draft.HandleProblem = "Someone has that handle already."
			}
		}
		page.Response().WriteHeader(http.StatusUnprocessableEntity)
	}
	return Stack(siteHeader(""), accountForm("Join Ripple", "Join", signUpPath, draft, true)).Gap(6)
}

// signInPage signs someone in. A wrong handle and a wrong password get
// the same answer.
func signInPage(page *Page) IsComponent {
	draft := AccountDraft{}
	if page.Request().Method == http.MethodPost {
		draft.Handle = page.Request().FormValue(handleField)
		if account, ok := directory.SignIn(draft.Handle, page.Request().FormValue(passwordField)); ok {
			sessions.Start(page.Response(), account.Handle)
			return seeOther(page, homePath)
		}
		draft.Problem = "That handle and password do not match."
		page.Response().WriteHeader(http.StatusUnauthorized)
	}
	return Stack(siteHeader(""), accountForm("Sign in", "Sign in", signInPath, draft, false)).Gap(6)
}

// signOutPage signs out on a post, and asks with a button otherwise, so
// a link alone cannot sign anyone out.
func signOutPage(page *Page) IsComponent {
	if page.Request().Method == http.MethodPost {
		sessions.End(page.Response(), page.Request())
		return seeOther(page, homePath)
	}
	return Form(Button(Text("Sign out")).TypeSubmit()).Action(signOutPath).MethodPost()
}

// accountForm is the form of both pages: a handle, on sign-up a name,
// and a password the browser may fill in or suggest.
func accountForm(title, action, path string, draft AccountDraft, signingUp bool) IsComponent {
	password := PasswordInput().Name(passwordField).Required().AutoCompleteCurrentPassword()
	if signingUp {
		password = PasswordInput().Name(passwordField).Required().AutoCompleteNewPassword().MinimumLength(shortestPassword)
	}
	return Stack(
		Heading(Text(title)).Size2xl(),
		If(draft.Problem != "", Alert(AlertTitle(Text(draft.Problem))).StatusError()),
		Form(
			Stack(
				labelledField("Handle", draft.HandleProblem, Input().Name(handleField).Value(draft.Handle).Required().AutoComplete("username")),
				If(signingUp, labelledField("Name", draft.NameProblem, Input().Name(nameField).Value(draft.Name).Required().AutoComplete("name"))),
				labelledField("Password", "", password),
				Button(Text(action)).TypeSubmit().PaletteTeal(),
			).Gap(4).AlignStart(),
		).Action(path).MethodPost(),
	).Gap(6).Component().MaxWMd()
}

// labelledField is a labelled field around control, marked invalid with
// problem when there is one.
func labelledField(label string, problem string, control IsComponent) IsComponent {
	labelled := Field(FieldLabel(Text(label)), control, If(problem != "", FieldErrorText(FieldErrorIcon(), Text(problem))))
	if problem != "" {
		labelled = labelled.Invalid()
	}
	return labelled
}
