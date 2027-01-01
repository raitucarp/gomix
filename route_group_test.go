package gomix

import (
	"net/http"
	"strings"
	"testing"
)

// marking is middleware that adds name to the X-Passed header, to show the
// order requests pass through it.
func marking(name string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			writer.Header().Add("X-Passed", name)
			next.ServeHTTP(writer, request)
		})
	}
}

func refusing(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Header.Get(string(HeaderAuthorization)) != "staff" {
			Forbidden("Only staff may do this.").ServeHTTP(writer, request)
			return
		}
		next.ServeHTTP(writer, request)
	})
}

func groupedAPI() http.Handler {
	return AppHandler(RestAPI(
		UseMiddleware(marking("api")),
		Get(shelfBookRoute, nothingAt),
		OperationGroup(
			Delete(shelfBookRoute, nothingAt),
			UseMiddleware(marking("outer"), refusing),
			OperationGroup(
				UseMiddleware(marking("inner")),
				Put(shelfBookRoute, nothingAt),
			),
		),
	))
}

func TestMiddlewareWrapsItsGroupOutermostFirst(t *testing.T) {
	request := func(method Method) []string {
		recorder := callWith(t, groupedAPI(), method, "/api/books/1", http.Header{string(HeaderAuthorization): {"staff"}})
		if recorder.Code != http.StatusNoContent {
			t.Fatalf("%s: status %d:\n%s", method, recorder.Code, recorder.Body)
		}
		return recorder.Header().Values("X-Passed")
	}
	for method, want := range map[Method]string{
		MethodGet:    "api",
		MethodDelete: "api outer",
		MethodPut:    "api outer inner",
	} {
		if got := strings.Join(request(method), " "); got != want {
			t.Errorf("%s passed through %q, want %q", method, got, want)
		}
	}
}

func TestMiddlewareTurnsARequestDownWithAProblem(t *testing.T) {
	recorder := callWith(t, groupedAPI(), MethodDelete, "/api/books/1", nil)
	if problem := problemIn(t, recorder); problem.Status != StatusForbidden || problem.Detail != "Only staff may do this." {
		t.Errorf("problem %+v", problem)
	}
	if recorder := callWith(t, groupedAPI(), MethodGet, "/api/books/1", nil); recorder.Code != http.StatusNoContent {
		t.Errorf("an operation outside the group was refused: %d", recorder.Code)
	}
}

func TestGroupsTagTheirOperations(t *testing.T) {
	app := newApplication(RestAPI(
		GroupTags("Books"),
		Get(shelfBookRoute, nothingAt),
		OperationGroup(GroupTags("Staff"), Delete(shelfBookRoute, nothingAt, OperationTags("Danger"))),
	))
	document := app.OpenAPIDocument()
	item := document.Paths["/api/books/{id}"]
	if got := strings.Join(item.Get.Tags, " "); got != "Books" {
		t.Errorf("get tags %q", got)
	}
	if got := strings.Join(item.Delete.Tags, " "); got != "Books Staff Danger" {
		t.Errorf("delete tags %q", got)
	}
	var names []string
	for _, tag := range document.Tags {
		names = append(names, tag.Name)
	}
	if got := strings.Join(names, " "); got != "Books Staff Danger" {
		t.Errorf("document tags %q", got)
	}
}
