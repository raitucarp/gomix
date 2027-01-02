package gomix

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/raitucarp/gomix/validation"
)

type newMember struct {
	Name  string `json:"name" form:"name" validate:"required,maximum-length=10"`
	Email string `json:"email" form:"email" validate:"required,email"`
	Age   int    `json:"age" form:"age" validate:"minimum=13"`
}

var memberRoute = NewRoute[Nothing]("/api/members")

// memberCheck is a member whose Validate refuses a name the tags allow.
type memberCheck struct {
	newMember
}

func (member memberCheck) Validate() error {
	var failures validation.Errors
	if member.Name == "root" {
		failures = append(failures, validation.Fail("name", validation.Messages.OneOf()))
	}
	return failures.Err()
}

func membersAPI() http.Handler {
	return AppHandler(RestAPI(
		Post(memberRoute, func(request Request[Nothing, memberCheck]) (*Response[Nothing], error) {
			return NoContent(), nil
		}),
	))
}

func memberCall(t *testing.T, mediaType MediaType, body, language string) (*httptest.ResponseRecorder, Problem) {
	t.Helper()
	request := httptest.NewRequest(http.MethodPost, "/api/members", strings.NewReader(body))
	request.Header.Set(string(HeaderContentType), string(mediaType))
	request.Header.Set(string(HeaderAcceptLanguage), language)
	recorder := httptest.NewRecorder()
	membersAPI().ServeHTTP(recorder, request)
	if recorder.Code == http.StatusNoContent {
		return recorder, Problem{}
	}
	return recorder, problemIn(t, recorder)
}

func TestARestBodyIsCheckedByItsTagsInTheClientsLanguage(t *testing.T) {
	recorder, problem := memberCall(t, MediaTypeJSON, `{"name":"","email":"nobody","age":9}`, "id-ID,id;q=0.9")
	want := []FieldProblem{
		{Field: "name", Detail: "Kolom ini wajib diisi."},
		{Field: "email", Detail: "Masukkan alamat email yang valid."},
		{Field: "age", Detail: "Nilai minimum: 13."},
	}
	if recorder.Code != http.StatusUnprocessableEntity || len(problem.Fields) != len(want) {
		t.Fatalf("status %d, problem %+v", recorder.Code, problem)
	}
	for index, field := range want {
		if problem.Fields[index] != field {
			t.Errorf("field %d is %+v, want %+v", index, problem.Fields[index], field)
		}
	}
	if recorder, _ := memberCall(t, MediaTypeJSON, `{"name":"Ada","email":"ada@example.com","age":36}`, ""); recorder.Code != http.StatusNoContent {
		t.Errorf("a valid member got %d", recorder.Code)
	}
}

func TestAFormFieldThatCannotBeReadFailsOnItsOwn(t *testing.T) {
	form := url.Values{"name": {"Ada"}, "email": {"ada@example.com"}, "age": {"many"}}
	recorder, problem := memberCall(t, MediaTypeForm, form.Encode(), "en")
	if recorder.Code != http.StatusUnprocessableEntity || len(problem.Fields) != 1 ||
		problem.Fields[0] != (FieldProblem{Field: "age", Detail: "Enter a valid value."}) {
		t.Errorf("status %d, problem %+v", recorder.Code, problem)
	}
}

func TestValidateRunsOnceTheTagsPass(t *testing.T) {
	recorder, problem := memberCall(t, MediaTypeJSON, `{"name":"root","email":"root@example.com","age":40}`, "en")
	if recorder.Code != http.StatusUnprocessableEntity || len(problem.Fields) != 1 || problem.Fields[0].Field != "name" {
		t.Errorf("status %d, problem %+v", recorder.Code, problem)
	}
	_, problem = memberCall(t, MediaTypeJSON, `{"name":"root","email":"","age":40}`, "en")
	if len(problem.Fields) != 1 || problem.Fields[0].Field != "email" {
		t.Errorf("Validate ran before the tags passed: %+v", problem)
	}
}

func posted(values url.Values) heldRequest {
	request := httptest.NewRequest(http.MethodPost, "/join", strings.NewReader(values.Encode()))
	request.Header.Set(string(HeaderContentType), string(MediaTypeForm))
	return heldRequest{request}
}

func TestBindFormReadsAndChecksAPostedForm(t *testing.T) {
	member, failures := BindForm[memberCheck](posted(url.Values{"name": {"Ada"}, "email": {"ada@example.com"}, "age": {"36"}}))
	if failures != nil || member.Name != "Ada" || member.Age != 36 {
		t.Errorf("read %+v with %v", member, failures)
	}
	member, failures = BindForm[memberCheck](posted(url.Values{"name": {"Ada Lovelace-King"}, "email": {"ada"}, "age": {"x"}}))
	if len(failures) != 3 || member.Name != "Ada Lovelace-King" {
		t.Fatalf("read %+v with %v", member, failures)
	}
	for index, rule := range []validation.Rule{validation.RuleInvalid, validation.RuleMaximumLength, validation.RuleEmail} {
		if failures[index].Rule != rule {
			t.Errorf("failure %d is %s, want %s", index, failures[index].Rule, rule)
		}
	}
	if _, failures := BindForm[memberCheck](posted(url.Values{"name": {"root"}, "email": {"root@example.com"}})); len(failures) != 1 || failures[0].Rule != validation.RuleCustom {
		t.Errorf("Validate's failure came back as %v", failures)
	}
}

func TestBindFormTurnsDownAFormTooLarge(t *testing.T) {
	_, failures := BindForm[newMember](posted(url.Values{"name": {strings.Repeat("a", bodyLimit+1)}}))
	if failure, found := failures.For(""); !found || failure.Rule != validation.RuleInvalid {
		t.Errorf("a form too large gave %v", failures)
	}
}
