package gomix

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

// guestbook is a module with a little of everything.
type guestbook struct {
	installs *int
	stopped  *bool
}

func (guestbook) ModuleName() string { return "guestbook" }

func (module guestbook) Install(installer *ModuleInstaller) {
	*module.installs++
	installer.Require(badges)
	installer.Use(
		Web(PageAt("/guestbook", PageTitle("Guestbook"), textPage("Sign the guestbook"))),
		RestAPI(Get(NewRoute[Nothing]("/api/entries"), func(request Request[Nothing, Nothing]) (*Response[[]string], error) {
			return JSON([]string{"Ada was here"}), nil
		})),
	)
	installer.Route(MethodGet, "/guestbook/feed", http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Write([]byte("feed"))
	}))
	installer.Assets(fstest.MapFS{"guestbook/ink.txt": {Data: []byte("ink")}})
	installer.Middleware(tagging("guestbook"))
	installer.OnServerShutdown(func(ctx context.Context) error {
		*module.stopped = true
		return nil
	})
}

var badges = NewModule("badges", func(installer *ModuleInstaller) {
	installer.Route(MethodGet, "/badges", http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Write([]byte("badges"))
	}))
})

func TestAModuleInstallsEverythingItBringsOnce(t *testing.T) {
	installs, stopped := 0, false
	module := guestbook{installs: &installs, stopped: &stopped}
	app := newApplication(Modules(module, module, badges), Modules(module))
	if installs != 1 {
		t.Errorf("the module installed %d times", installs)
	}
	handler := app.handler()
	for path, want := range map[string]string{
		"/guestbook":         "Sign the guestbook",
		"/api/entries":       `["Ada was here"]`,
		"/guestbook/feed":    "feed",
		"/guestbook/ink.txt": "ink",
		"/badges":            "badges",
	} {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), want) {
			t.Errorf("%s: %d %s", path, recorder.Code, recorder.Body)
		}
		if recorder.Header().Get("X-Passed") == "" {
			t.Errorf("%s did not pass through the module's middleware", path)
		}
	}
	if err := app.runStopping(); err != nil || !stopped {
		t.Errorf("the module's shutdown hook did not run: %v", err)
	}
}

func TestUseTurnsAwayOptionsThatBelongElsewhere(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("a page's option was taken")
		}
	}()
	newApplication(Modules(NewModule("lost", func(installer *ModuleInstaller) {
		installer.Use(PageTitle("Lost"))
	})))
}
