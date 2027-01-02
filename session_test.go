package gomix

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// testSecret is a secret long enough to seal with.
var testSecret = bytes.Repeat([]byte("s"), 32)

var visitsKey = NewSessionKey[int]("visits")

// countingPage counts the visitor's visits in their session.
func countingPage(page *Page) components.IsComponent {
	visits, _ := visitsKey.Get(page)
	visits++
	visitsKey.Put(page, visits)
	return element.Text(fmt.Sprintf("visit %d", visits))
}

// visit asks handler for path, sending cookies, and keeps those it sets.
func visit(t *testing.T, handler http.Handler, cookies map[string]*http.Cookie, path string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(http.MethodGet, path, nil)
	for _, cookie := range cookies {
		request.AddCookie(cookie)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	for _, cookie := range recorder.Result().Cookies() {
		if cookie.MaxAge < 0 {
			delete(cookies, cookie.Name)
			continue
		}
		cookies[cookie.Name] = cookie
	}
	return recorder
}

func TestASessionRemembersAVisitorInEveryStore(t *testing.T) {
	stores := map[string]SessionOption{
		"cookie":           SessionSecrets(testSecret),
		"encrypted cookie": func(settings *sessionSettings) { SessionSecrets(testSecret)(settings); SessionEncrypted()(settings) },
		"memory":           SessionStoredIn(NewMemorySessionStore()),
	}
	for name, store := range stores {
		t.Run(name, func(t *testing.T) {
			handler := AppHandler(Sessions(store), Web(PageAt("/", PageComponent(countingPage))))
			cookies := map[string]*http.Cookie{}
			for want := 1; want <= 3; want++ {
				body := visit(t, handler, cookies, "/").Body.String()
				if !strings.Contains(body, fmt.Sprintf("visit %d", want)) {
					t.Fatalf("visit %d shows %s", want, body)
				}
			}
			cookie := cookies["gomix-session"]
			if cookie == nil || !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode {
				t.Errorf("session cookie = %+v", cookie)
			}
		})
	}
}

func TestAnUnchangedSessionSetsNoCookie(t *testing.T) {
	handler := AppHandler(Sessions(SessionSecrets(testSecret)), Web(PageAt("/", PageComponent(func(page *Page) components.IsComponent {
		visitsKey.Get(page)
		return element.Text("read only")
	}))))
	if cookies := visit(t, handler, map[string]*http.Cookie{}, "/").Result().Cookies(); len(cookies) != 0 {
		t.Errorf("a session only read set %v", cookies)
	}
}

func TestACookieChangedByTheBrowserIsNotTrusted(t *testing.T) {
	store := NewCookieSessionStore(testSecret)
	token, _ := store.Save(context.Background(), "", SessionValues{"visits": []byte("1")}, time.Now().Add(time.Hour))
	payload, signed, _ := strings.Cut(token, ".")
	forged := payload[:len(payload)-2] + "xx." + signed
	if values, _ := store.Load(context.Background(), forged); values != nil {
		t.Errorf("a forged session loaded as %v", values)
	}
	if values, _ := NewCookieSessionStore(bytes.Repeat([]byte("o"), 32)).Load(context.Background(), token); values != nil {
		t.Errorf("a session sealed with another secret loaded as %v", values)
	}
}

func TestAReplacedSecretStillOpensItsSessions(t *testing.T) {
	old := bytes.Repeat([]byte("o"), 32)
	token, _ := NewCookieSessionStore(old).Save(context.Background(), "", SessionValues{"a": []byte("1")}, time.Now().Add(time.Hour))
	if values, _ := NewCookieSessionStore(testSecret, old).Load(context.Background(), token); string(values["a"]) != "1" {
		t.Errorf("the old secret's session did not open: %v", values)
	}
}

func TestAnEncryptedSessionCannotBeRead(t *testing.T) {
	store := NewCookieSessionStore(testSecret).Encrypted()
	token, _ := store.Save(context.Background(), "", SessionValues{"secret": []byte(`"hidden words"`)}, time.Now().Add(time.Hour))
	if strings.Contains(token, "hidden") || strings.Contains(token, ".") {
		t.Errorf("the encrypted session is readable: %s", token)
	}
	if values, _ := store.Load(context.Background(), token); string(values["secret"]) != `"hidden words"` {
		t.Errorf("the encrypted session did not open: %v", values)
	}
}

func TestExpiredSessionsAreForgotten(t *testing.T) {
	now := time.Now()
	cookieStore := NewCookieSessionStore(testSecret)
	memoryStore := NewMemorySessionStore()
	for name, store := range map[string]SessionStore{"cookie": cookieStore, "memory": memoryStore} {
		token, _ := store.Save(context.Background(), "", SessionValues{"a": []byte("1")}, now.Add(time.Minute))
		cookieStore.now = func() time.Time { return now.Add(2 * time.Minute) }
		memoryStore.now = cookieStore.now
		if values, _ := store.Load(context.Background(), token); values != nil {
			t.Errorf("%s: an expired session loaded as %v", name, values)
		}
		cookieStore.now, memoryStore.now = time.Now, time.Now
	}
}

func TestAMemoryStoreGivesItsOwnTokens(t *testing.T) {
	store := NewMemorySessionStore()
	token, _ := store.Save(context.Background(), "chosen-by-the-browser", SessionValues{}, time.Now().Add(time.Hour))
	if token == "chosen-by-the-browser" {
		t.Error("the browser chose its session's token")
	}
	again, _ := store.Save(context.Background(), token, SessionValues{}, time.Now().Add(time.Hour))
	if again != token {
		t.Error("saving a known session changed its token")
	}
}

func TestRenewAndDestroy(t *testing.T) {
	store := NewMemorySessionStore()
	renew := func(page *Page) components.IsComponent {
		SessionOf(page).Renew()
		return element.Text("renewed")
	}
	destroy := func(page *Page) components.IsComponent {
		SessionOf(page).Destroy()
		return element.Text("destroyed")
	}
	handler := AppHandler(Sessions(SessionStoredIn(store)), Web(
		PageAt("/", PageComponent(countingPage)),
		PageAt("/renew", PageComponent(renew)),
		PageAt("/destroy", PageComponent(destroy)),
	))
	cookies := map[string]*http.Cookie{}
	visit(t, handler, cookies, "/")
	first := cookies["gomix-session"].Value
	visit(t, handler, cookies, "/renew")
	if renewed := cookies["gomix-session"].Value; renewed == first {
		t.Error("Renew kept the token")
	}
	if values, _ := store.Load(context.Background(), first); values != nil {
		t.Error("the old token still reaches the session")
	}
	if body := visit(t, handler, cookies, "/").Body.String(); !strings.Contains(body, "visit 2") {
		t.Errorf("the renewed session lost its values: %s", body)
	}
	visit(t, handler, cookies, "/destroy")
	if _, kept := cookies["gomix-session"]; kept {
		t.Error("Destroy kept the cookie")
	}
	if store.Count() != 0 {
		t.Errorf("the store keeps %d sessions after Destroy", store.Count())
	}
}

func TestTakeReadsAValueOnce(t *testing.T) {
	session := &Session{values: SessionValues{}}
	notice := NewSessionKey[string]("notice")
	notice.PutIn(session, "Saved")
	if value, found := notice.TakeIn(session); !found || value != "Saved" {
		t.Errorf("Take = %q, %v", value, found)
	}
	if _, found := notice.TakeIn(session); found {
		t.Error("a value was taken twice")
	}
}

func TestASessionOfAnAppWithoutSessionsIsNotKept(t *testing.T) {
	if SessionOf(heldRequest{httptest.NewRequest(http.MethodGet, "/", nil)}).Kept() {
		t.Error("an app without Sessions kept a session")
	}
}

func TestASessionOverHTTPSHasASecureCookie(t *testing.T) {
	handler := AppHandler(Sessions(SessionSecrets(testSecret)), Web(PageAt("/", PageComponent(countingPage))))
	request := httptest.NewRequest(http.MethodGet, "https://example.com/", nil)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if cookies := recorder.Result().Cookies(); len(cookies) != 1 || !cookies[0].Secure {
		t.Errorf("cookies = %v", cookies)
	}
}

func TestATooLargeSessionIsRefused(t *testing.T) {
	store := NewCookieSessionStore(testSecret)
	large := SessionValues{"a": []byte(`"` + strings.Repeat("x", 5000) + `"`)}
	if _, err := store.Save(context.Background(), "", large, time.Now().Add(time.Hour)); err == nil {
		t.Error("a session larger than a cookie was saved")
	}
}

func TestSessionsServeManyVisitorsAtOnce(t *testing.T) {
	store := NewMemorySessionStore()
	handler := AppHandler(Sessions(SessionStoredIn(store)), Web(PageAt("/", PageComponent(countingPage))))
	var visitors sync.WaitGroup
	failures := make(chan string, 64)
	for visitor := range 16 {
		visitors.Go(func() {
			cookies := map[string]*http.Cookie{}
			for want := 1; want <= 5; want++ {
				request := httptest.NewRequest(http.MethodGet, "/", nil)
				for _, cookie := range cookies {
					request.AddCookie(cookie)
				}
				recorder := httptest.NewRecorder()
				handler.ServeHTTP(recorder, request)
				for _, cookie := range recorder.Result().Cookies() {
					cookies[cookie.Name] = cookie
				}
				if !strings.Contains(recorder.Body.String(), fmt.Sprintf("visit %d", want)) {
					failures <- fmt.Sprintf("visitor %d, visit %d", visitor, want)
				}
			}
		})
	}
	visitors.Wait()
	close(failures)
	for failure := range failures {
		t.Error(failure)
	}
	if store.Count() != 16 {
		t.Errorf("the store keeps %d sessions, want 16", store.Count())
	}
}

func TestOneSessionIsSafeAcrossGoroutines(t *testing.T) {
	session := &Session{values: SessionValues{}}
	var writers sync.WaitGroup
	for index := range 32 {
		writers.Go(func() {
			key := NewSessionKey[int](fmt.Sprintf("key-%d", index))
			key.PutIn(session, index)
			key.GetIn(session)
		})
	}
	writers.Wait()
	if values, _, _, _, _ := session.snapshot(); len(values) != 32 {
		t.Errorf("the session kept %d values, want 32", len(values))
	}
}
