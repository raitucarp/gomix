package gomix

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestCookieBuildsEveryAttribute(t *testing.T) {
	cookie := Cookie("theme").Value("dark").Domain("example.com").Path("/shop").
		SameSiteStrict().Secure().HttpOnly().MaximumAge(90 * time.Minute).HTTPCookie()
	written := cookie.String()
	for _, want := range []string{"theme=dark", "Path=/shop", "Domain=example.com", "Max-Age=5400", "HttpOnly", "Secure", "SameSite=Strict"} {
		if !strings.Contains(written, want) {
			t.Errorf("%s lacks %s", written, want)
		}
	}
}

func TestCookieHoldsForTheWholeSiteByDefault(t *testing.T) {
	if path := Cookie("a").HTTPCookie().Path; path != "/" {
		t.Errorf("path = %q, want /", path)
	}
}

func TestSameSiteNoneIsSecure(t *testing.T) {
	cookie := Cookie("widget").SameSiteNone().HTTPCookie()
	if !cookie.Secure || cookie.SameSite != http.SameSiteNoneMode {
		t.Errorf("SameSiteNone gave %+v", cookie)
	}
}

func TestExpireDeletesTheCookie(t *testing.T) {
	for name, cookie := range map[string]*ResponseCookie{
		"Expire":         Cookie("a").Value("b").Expire(),
		"no maximum age": Cookie("a").Value("b").MaximumAge(0),
	} {
		if written := cookie.HTTPCookie().String(); !strings.Contains(written, "Max-Age=0") {
			t.Errorf("%s: %s does not delete the cookie", name, written)
		}
	}
}

func TestCloneLeavesTheOriginalAlone(t *testing.T) {
	original := Cookie("a").Value("one")
	original.Clone().Value("two")
	if value := original.HTTPCookie().Value; value != "one" {
		t.Errorf("the original changed to %q", value)
	}
}

func TestResponseSetsABuiltCookie(t *testing.T) {
	recorder := httptest.NewRecorder()
	NoContent().SetCookie(Cookie("seen").Value("yes").HttpOnly()).write(recorder, httptest.NewRequest(http.MethodGet, "/", nil), nil)
	if header := recorder.Header().Get("Set-Cookie"); !strings.HasPrefix(header, "seen=yes") || !strings.Contains(header, "HttpOnly") {
		t.Errorf("Set-Cookie = %q", header)
	}
}
