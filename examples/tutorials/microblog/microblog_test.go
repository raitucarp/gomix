package microblog

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

// A password matches only itself, and the same password hashes
// differently each time.
func TestPasswords(t *testing.T) {
	kept := newPassword("correct horse battery")
	if !kept.Matches("correct horse battery") || kept.Matches("correct horse") {
		t.Error("the password matched wrongly")
	}
	if string(newPassword("same").hash) == string(newPassword("same").hash) {
		t.Error("two hashes of one password are the same: the salt is missing")
	}
}

// A handle is taken once; signing in needs the right password.
func TestDirectory(t *testing.T) {
	people := NewDirectory()
	if _, err := people.Register("ada", "Ada", "difference engine"); err != nil {
		t.Fatal(err)
	}
	if _, err := people.Register("ada", "Another Ada", "analytical engine"); err != errHandleTaken {
		t.Errorf("want the handle taken, got %v", err)
	}
	if _, ok := people.SignIn("ada", "difference engine"); !ok {
		t.Error("the right password was refused")
	}
	if _, ok := people.SignIn("ada", "wrong password"); ok {
		t.Error("a wrong password was let in")
	}
}

// A session starts with an HttpOnly, SameSite cookie and ends for good.
func TestSessions(t *testing.T) {
	store := NewSessions()
	started := httptest.NewRecorder()
	store.Start(started, "ada")
	cookie := started.Result().Cookies()[0]
	if !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode || len(cookie.Value) < 40 {
		t.Errorf("cookie: %+v", cookie)
	}
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.AddCookie(cookie)
	if reader := store.Reader(request); reader != "ada" {
		t.Errorf("reader: %q", reader)
	}
	store.End(httptest.NewRecorder(), request)
	if reader := store.Reader(request); reader != "" {
		t.Errorf("after signing out the cookie still works for %q", reader)
	}
}

// The timeline holds the reader's posts and those they follow, newest
// first, a page at a time; likes toggle.
func TestFeed(t *testing.T) {
	people := NewDirectory()
	stream := NewFeed(people)
	for index := range 9 {
		author := []string{"ada", "bo", "cy"}[index%3]
		stream.Publish(author, "post", time.Unix(int64(index), 0))
	}
	stream.ToggleFollow("ada", "bo")
	posts, more := stream.Page("ada", stream.Timeline("ada"), 0, 4)
	if len(posts) != 4 || !more || posts[0].Number != 8 {
		t.Errorf("first page: %d posts from %d, more %v", len(posts), posts[0].Number, more)
	}
	older, more := stream.Page("ada", stream.Timeline("ada"), posts[3].Number, 4)
	if len(older) != 2 || more {
		t.Errorf("second page: %d posts, more %v", len(older), more)
	}
	if liked, _ := stream.ToggleLike(1, "bo"); !liked.Liked || liked.Likes != 1 {
		t.Errorf("like: %+v", liked)
	}
	if unliked, _ := stream.ToggleLike(1, "bo"); unliked.Liked || unliked.Likes != 0 {
		t.Errorf("unlike: %+v", unliked)
	}
}

// Sign-up checks the handle, the name and the password's length.
func TestReadSignUp(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(url.Values{handleField: {"Bad Handle!"}, nameField: {""}, passwordField: {"short"}}.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	draft := readSignUp(request)
	if draft.HandleProblem == "" || draft.NameProblem == "" || draft.Problem == "" {
		t.Errorf("draft: %+v", draft)
	}
}

// Likes post through htmx; the marker loads older posts when revealed.
func TestMarkup(t *testing.T) {
	card := strings.ReplaceAll(Render(SamplePostCard()), `"`, "")
	for _, want := range []string{"hx-post=/fragments/posts/7/like", "hx-target=this", "href=/people/aiko/", "Take back your like"} {
		if !strings.Contains(card, want) {
			t.Errorf("card: want %q in %s", want, card)
		}
	}
	posts := []Post{samplePost}
	marker := strings.ReplaceAll(Render(TimelinePosts(posts, true, "aiko", "")[1]), `"`, "")
	for _, want := range []string{"hx-get=/fragments/posts/older?", "before=7", "author=aiko", "hx-trigger=revealed"} {
		if !strings.Contains(marker, want) {
			t.Errorf("marker: want %q in %s", want, marker)
		}
	}
}
