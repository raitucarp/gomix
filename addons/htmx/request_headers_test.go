package htmx_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/raitucarp/gomix/addons/htmx"
)

func TestSourceAndTargetOfARequest(t *testing.T) {
	cases := []struct {
		name         string
		headers      map[string]string
		source, into string
	}{
		{"with ids", map[string]string{"HX-Request": "true", "HX-Source": "button#save", "HX-Target": "div#my%20results"}, "save", "my results"},
		{"without ids", map[string]string{"HX-Request": "true", "HX-Source": "a", "HX-Target": "body"}, "", ""},
		{"not from htmx", map[string]string{}, "", ""},
	}
	for _, test := range cases {
		request := httptest.NewRequest(http.MethodGet, "/", nil)
		for name, value := range test.headers {
			request.Header.Set(name, value)
		}
		if got := htmx.SourceID(request); got != test.source {
			t.Errorf("%s: SourceID is %q, want %q", test.name, got, test.source)
		}
		if got := htmx.TargetID(request); got != test.into {
			t.Errorf("%s: TargetID is %q, want %q", test.name, got, test.into)
		}
	}
}

// chatForm is a message a socket reads.
type chatForm struct {
	htmx.SocketRequest
	Text string `json:"text"`
}

func TestSocketRequest(t *testing.T) {
	message := `{"text":"hi","headers":{"HX-Request":"true","HX-Source":"form#chat","HX-Target":"ul#log","HX-Current-URL":"http://x/"}}`
	var form chatForm
	if err := json.Unmarshal([]byte(message), &form); err != nil {
		t.Fatal(err)
	}
	if form.Text != "hi" || form.Headers.Request != "true" || form.Headers.CurrentAddress != "http://x/" {
		t.Errorf("read %+v", form)
	}
	if got := form.Headers.SourceID(); got != "chat" {
		t.Errorf("SourceID is %q", got)
	}
	if got := form.Headers.TargetID(); got != "log" {
		t.Errorf("TargetID is %q", got)
	}
}
