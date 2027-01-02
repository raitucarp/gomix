package gomix

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// quickCost keeps the tests fast; apps use DefaultPasswordCost.
var quickCost = PasswordCost{Memory: 64, Passes: 1, Threads: 1}

func TestAPasswordHashMatchesItsPasswordAlone(t *testing.T) {
	hash := HashPasswordAt("correct horse", quickCost)
	if !strings.HasPrefix(string(hash), "$argon2id$v=19$m=64,t=1,p=1$") {
		t.Errorf("hash = %s", hash)
	}
	if !hash.Matches("correct horse") {
		t.Error("the password does not match its hash")
	}
	if hash.Matches("correct horse ") || hash.Matches("") {
		t.Error("another password matches")
	}
	if HashPasswordAt("correct horse", quickCost) == hash {
		t.Error("two hashes of one password are the same")
	}
}

func TestAHashAtAnotherCostNeedsRehash(t *testing.T) {
	hash := HashPasswordAt("secret", quickCost)
	if hash.NeedsRehash(quickCost) {
		t.Error("a hash at its own cost needs a rehash")
	}
	if !hash.NeedsRehash(DefaultPasswordCost) {
		t.Error("a hash at another cost needs no rehash")
	}
	if !PasswordHash("$2a$10$bcrypt").NeedsRehash(quickCost) || PasswordHash("nonsense").Matches("nonsense") {
		t.Error("text that is no argon2id hash was read as one")
	}
}

func TestTheDefaultCostHashesAndMatches(t *testing.T) {
	hash := HashPassword("default")
	if !hash.Matches("default") || hash.NeedsRehash(DefaultPasswordCost) {
		t.Errorf("the default cost's hash %s does not work", hash)
	}
}

// authApp signs visitors in and out and keeps an account page and an API
// to signed-in users.
func authApp() http.Handler {
	staffOnly := RequireUserWhere(func(user UserID) bool { return user == "ada" }, "/sign-in")
	return AppHandler(
		Sessions(SessionSecrets(testSecret)),
		Web(
			PageAt("/sign-in", PageComponent(func(page *Page) components.IsComponent {
				SignIn(page, UserID(page.Request().URL.Query().Get("as")))
				return element.Text("signed in")
			})),
			PageAt("/sign-out", PageComponent(func(page *Page) components.IsComponent {
				SignOut(page)
				return element.Text("signed out")
			})),
			PageAt("/account", PageComponent(func(page *Page) components.IsComponent {
				user, _ := SignedInUser(page)
				return element.Text("account of " + string(user))
			}), PageMiddleware(RequireUser("/sign-in"))),
		),
		RestAPI(OperationGroup(
			UseMiddleware(staffOnly),
			Get(NewRoute[struct{}]("/api/staff"), func(request Request[struct{}, Nothing]) (*Response[string], error) {
				return PlainText("staff"), nil
			}),
		)),
	)
}

func ask(handler http.Handler, cookies map[string]*http.Cookie, path string, accept string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodGet, path, nil)
	if accept != "" {
		request.Header.Set("Accept", accept)
	}
	for _, cookie := range cookies {
		request.AddCookie(cookie)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	for _, cookie := range recorder.Result().Cookies() {
		if cookie.MaxAge < 0 {
			delete(cookies, cookie.Name)
		} else {
			cookies[cookie.Name] = cookie
		}
	}
	return recorder
}

const browserAccept = "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8"

func TestRequireUserSendsAPageVisitorToSignIn(t *testing.T) {
	handler := authApp()
	recorder := ask(handler, map[string]*http.Cookie{}, "/account?tab=1", browserAccept)
	if recorder.Code != http.StatusSeeOther {
		t.Fatalf("status %d", recorder.Code)
	}
	if location := recorder.Header().Get("Location"); location != "/sign-in?next=%2Faccount%3Ftab%3D1" {
		t.Errorf("Location = %s", location)
	}
}

func TestRequireUserAnswersScriptsWithUnauthorized(t *testing.T) {
	handler := authApp()
	if recorder := ask(handler, map[string]*http.Cookie{}, "/api/staff", "application/json"); recorder.Code != http.StatusUnauthorized {
		t.Errorf("an API request got %d", recorder.Code)
	}
	request := httptest.NewRequest(http.MethodGet, "/account", nil)
	request.Header.Set("Accept", browserAccept)
	request.Header.Set("HX-Request", "true")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusUnauthorized {
		t.Errorf("an htmx request got %d", recorder.Code)
	}
}

func TestASignedInVisitorPassesUntilSigningOut(t *testing.T) {
	handler := authApp()
	cookies := map[string]*http.Cookie{}
	ask(handler, cookies, "/sign-in?as=grace", browserAccept)
	if body := ask(handler, cookies, "/account", browserAccept).Body.String(); !strings.Contains(body, "account of grace") {
		t.Errorf("the account page shows %s", body)
	}
	if recorder := ask(handler, cookies, "/api/staff", ""); recorder.Code != http.StatusForbidden {
		t.Errorf("a user who is not staff got %d", recorder.Code)
	}
	ask(handler, cookies, "/sign-out", browserAccept)
	if recorder := ask(handler, cookies, "/account", browserAccept); recorder.Code != http.StatusSeeOther {
		t.Errorf("after signing out the account page answered %d", recorder.Code)
	}
	ask(handler, cookies, "/sign-in?as=ada", browserAccept)
	if recorder := ask(handler, cookies, "/api/staff", ""); recorder.Code != http.StatusOK {
		t.Errorf("staff got %d", recorder.Code)
	}
}

func TestSignInRenewsTheSession(t *testing.T) {
	store := NewMemorySessionStore()
	handler := AppHandler(Sessions(SessionStoredIn(store)), Web(
		PageAt("/", PageComponent(countingPage)),
		PageAt("/sign-in", PageComponent(func(page *Page) components.IsComponent {
			SignIn(page, "grace")
			return element.Text("in")
		})),
	))
	cookies := map[string]*http.Cookie{}
	ask(handler, cookies, "/", "")
	before := cookies["gomix-session"].Value
	ask(handler, cookies, "/sign-in", "")
	if cookies["gomix-session"].Value == before {
		t.Error("signing in kept the session's token")
	}
}

func TestNextAddressFollowsTheSitesOwnAddressesAlone(t *testing.T) {
	cases := map[string]string{
		"/account?tab=1":        "/account?tab=1",
		"https://evil.example/": "/",
		"//evil.example/":       "/",
		"/\\evil.example":       "/",
		"account":               "/",
		"":                      "/",
	}
	for next, want := range cases {
		request := httptest.NewRequest(http.MethodGet, "/sign-in?"+url.Values{NextQuery: {next}}.Encode(), nil)
		if got := NextAddress(heldRequest{request}, "/"); got != want {
			t.Errorf("next %q gave %q, want %q", next, got, want)
		}
	}
}
