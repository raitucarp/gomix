package gomix

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// commentPage shows a form that posts to itself, and says what it was
// sent on a post.
func commentPage(page *Page) components.IsComponent {
	if page.Request().Method == http.MethodPost {
		return element.Text("posted " + page.Request().FormValue("comment"))
	}
	return element.Form(element.Input().Name("comment")).Action("/").MethodPost()
}

// csrfApp is an app that checks forgery on a form page and an API.
func csrfApp() http.Handler {
	return AppHandler(
		CSRFProtection(),
		Web(
			PageAt("/", PageComponent(commentPage)),
			PageAt("/hooks/payment", PageComponent(commentPage), PageSkipsCSRFCheck()),
		),
		RestAPI(Post(NewRoute[struct{}]("/api/notes"), func(request Request[struct{}, noteBody]) (*Response[string], error) {
			return PlainText("noted " + request.Body.Text), nil
		})),
	)
}

type noteBody struct {
	Text string `form:"text" json:"text"`
}

var tokenPattern = regexp.MustCompile(`name=` + CSRFTokenField + ` value=([A-Za-z0-9_-]+)`)

// csrfTokenFromPage loads the form page and gives its token and cookies.
func csrfTokenFromPage(t *testing.T, handler http.Handler) (string, []*http.Cookie) {
	t.Helper()
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
	match := tokenPattern.FindStringSubmatch(recorder.Body.String())
	if match == nil {
		t.Fatalf("the form has no token: %s", recorder.Body.String())
	}
	return match[1], recorder.Result().Cookies()
}

func postForm(handler http.Handler, path string, values url.Values, cookies []*http.Cookie) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodPost, path, strings.NewReader(values.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for _, cookie := range cookies {
		request.AddCookie(cookie)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

func TestAFormCarriesATokenThatLetsItsPostThrough(t *testing.T) {
	handler := csrfApp()
	token, cookies := csrfTokenFromPage(t, handler)
	if len(cookies) != 1 || cookies[0].Name != "gomix-csrf" || !cookies[0].HttpOnly {
		t.Fatalf("cookies = %v", cookies)
	}
	recorder := postForm(handler, "/", url.Values{"comment": {"hello"}, CSRFTokenField: {token}}, cookies)
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), "posted hello") {
		t.Errorf("a post with its token got %d: %s", recorder.Code, recorder.Body.String())
	}
}

func TestAPostWithoutItsTokenIsForbidden(t *testing.T) {
	handler := csrfApp()
	token, cookies := csrfTokenFromPage(t, handler)
	cases := map[string]*httptest.ResponseRecorder{
		"no token":     postForm(handler, "/", url.Values{"comment": {"x"}}, cookies),
		"no cookie":    postForm(handler, "/", url.Values{"comment": {"x"}, CSRFTokenField: {token}}, nil),
		"forged token": postForm(handler, "/", url.Values{"comment": {"x"}, CSRFTokenField: {strings.Repeat("A", len(token))}}, cookies),
		"api form":     postForm(handler, "/api/notes", url.Values{"text": {"x"}}, cookies),
	}
	for name, recorder := range cases {
		if recorder.Code != http.StatusForbidden {
			t.Errorf("%s: status %d", name, recorder.Code)
		}
	}
}

func TestEveryPageCarriesADifferentToken(t *testing.T) {
	handler := csrfApp()
	first, cookies := csrfTokenFromPage(t, handler)
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.AddCookie(cookies[0])
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	second := tokenPattern.FindStringSubmatch(recorder.Body.String())[1]
	if first == second {
		t.Error("two pages carry the same token")
	}
	if len(recorder.Result().Cookies()) != 0 {
		t.Error("a visitor with a secret was given another")
	}
	if postForm(handler, "/", url.Values{CSRFTokenField: {first}}, cookies).Code != http.StatusOK {
		t.Error("an older page's token was refused")
	}
}

func TestHtmxSendsTheTokenInAHeader(t *testing.T) {
	handler := csrfApp()
	_, cookies := csrfTokenFromPage(t, handler)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
	headers := regexp.MustCompile(`hx-headers:inherited='([^']+)'`).FindStringSubmatch(recorder.Body.String())
	if headers == nil || !strings.Contains(headers[1], string(HeaderCSRFToken)) {
		t.Fatalf("the body tells htmx no token: %s", recorder.Body.String())
	}
	token, _ := csrfTokenFromPage(t, handler)
	request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader("comment=hx"))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Header.Set("HX-Request", "true")
	request.Header.Set(string(HeaderCSRFToken), token)
	request.AddCookie(cookies[0])
	// The token of another page load is checked against the first load's
	// cookie: tokens are made from one secret per visitor.
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusForbidden {
		t.Errorf("a token from another visitor's secret got %d", recorder.Code)
	}
	ownToken := tokenFor(t, handler, cookies)
	request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader("comment=hx"))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Header.Set(string(HeaderCSRFToken), ownToken)
	request.AddCookie(cookies[0])
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), "posted hx") {
		t.Errorf("a post with the token in its header got %d", recorder.Code)
	}
}

// tokenFor loads the form page as the visitor with cookies and gives its
// token.
func tokenFor(t *testing.T, handler http.Handler, cookies []*http.Cookie) string {
	t.Helper()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	for _, cookie := range cookies {
		request.AddCookie(cookie)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return tokenPattern.FindStringSubmatch(recorder.Body.String())[1]
}

func TestSafeMethodsJSONAndExemptRoutesAreNotChecked(t *testing.T) {
	handler := csrfApp()
	if recorder := postForm(handler, "/hooks/payment", url.Values{"comment": {"paid"}}, nil); recorder.Code != http.StatusOK {
		t.Errorf("an exempt page got %d", recorder.Code)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/notes", strings.NewReader(`{"text":"json"}`))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK || recorder.Body.String() != "noted json" {
		t.Errorf("a JSON post got %d: %s", recorder.Code, recorder.Body.String())
	}
}

func TestAnExemptOperationIsNotChecked(t *testing.T) {
	handler := AppHandler(CSRFProtection(), RestAPI(Post(NewRoute[struct{}]("/hooks/mail"), func(request Request[struct{}, noteBody]) (*Response[string], error) {
		return PlainText("got " + request.Body.Text), nil
	}, OperationSkipsCSRFCheck())))
	if recorder := postForm(handler, "/hooks/mail", url.Values{"text": {"mail"}}, nil); recorder.Code != http.StatusOK {
		t.Errorf("an exempt operation got %d", recorder.Code)
	}
}

func TestAMultipartFormKeepsItsBodyForTheHandler(t *testing.T) {
	handler := csrfApp()
	_, cookies := csrfTokenFromPage(t, handler)
	token := tokenFor(t, handler, cookies)
	for name, tokenFirst := range map[string]bool{"token first": true, "token last": false} {
		var body bytes.Buffer
		writer := multipart.NewWriter(&body)
		if tokenFirst {
			writer.WriteField(CSRFTokenField, token)
		}
		writer.WriteField("comment", strings.Repeat("long ", 2000))
		if !tokenFirst {
			writer.WriteField(CSRFTokenField, token)
		}
		writer.Close()
		request := httptest.NewRequest(http.MethodPost, "/", &body)
		request.Header.Set("Content-Type", writer.FormDataContentType())
		request.AddCookie(cookies[0])
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), "posted long long") {
			t.Errorf("%s: %d %.80s", name, recorder.Code, recorder.Body.String())
		}
	}
}

func TestCSRFTokenOfIsEmptyWithoutProtection(t *testing.T) {
	if token := CSRFTokenOf(heldRequest{httptest.NewRequest(http.MethodGet, "/", nil)}); token != "" {
		t.Errorf("token = %q", token)
	}
}
