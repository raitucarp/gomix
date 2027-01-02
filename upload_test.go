package gomix

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// pngStart is the start of a PNG picture, enough to be known as one.
var pngStart = append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 64)...)

// uploadPart is one part of a multipart form: a field, or a file when it
// has a file name.
type uploadPart struct {
	field, fileName, claimed string
	content                  []byte
}

// multipartBody is a form of parts, and its content type.
func multipartBody(t *testing.T, parts ...uploadPart) (*bytes.Buffer, string) {
	t.Helper()
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	for _, part := range parts {
		header := textproto.MIMEHeader{}
		if part.fileName == "" {
			header.Set("Content-Disposition", `form-data; name="`+part.field+`"`)
		} else {
			header.Set("Content-Disposition", `form-data; name="`+part.field+`"; filename="`+part.fileName+`"`)
			header.Set("Content-Type", part.claimed)
		}
		piece, err := writer.CreatePart(header)
		if err != nil {
			t.Fatal(err)
		}
		piece.Write(part.content)
	}
	writer.Close()
	return body, writer.FormDataContentType()
}

// receiving serves an upload endpoint that receives with policy, keeps
// the file it names "keep" at kept, and reports what it received.
func receiving(t *testing.T, policy *UploadPolicy, kept string) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		received, err := ReceiveUploads(heldRequest{request}, policy)
		if err != nil {
			problem, _ := err.(*Problem)
			problem.write(writer)
			return
		}
		if file, found := received.File("keep"); found {
			if err := file.MoveTo(kept); err != nil {
				t.Error(err)
			}
		}
		var names []string
		for _, file := range received.Files {
			names = append(names, file.Field+"="+file.Name+":"+string(file.MediaType)+":"+string(rune('0'+file.Size%10)))
		}
		writer.Write([]byte(received.Values.Get("title") + "|" + strings.Join(names, ",")))
	})
}

func upload(t *testing.T, handler http.Handler, parts ...uploadPart) *httptest.ResponseRecorder {
	t.Helper()
	body, contentType := multipartBody(t, parts...)
	// A server ends the request's context once it is answered, which
	// removes the files not moved.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	request := httptest.NewRequestWithContext(ctx, http.MethodPost, "/upload", body)
	request.Header.Set(string(HeaderContentType), contentType)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

// nothingLeftIn waits for folder to be empty.
func nothingLeftIn(t *testing.T, folder string) {
	t.Helper()
	eventually(t, "the temporary files going", func() bool { return len(leftIn(t, folder)) == 0 })
}

func leftIn(t *testing.T, folder string) []string {
	t.Helper()
	entries, err := os.ReadDir(folder)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

func TestUploadsArriveWithTheirSniffedTypesAndLeaveNoTrace(t *testing.T) {
	temporary, keeping := t.TempDir(), t.TempDir()
	kept := filepath.Join(keeping, "kept.png")
	policy := NewUploadPolicy().TemporaryFolder(temporary).Accept(MediaTypePNG, MediaTypeSVG)
	recorder := upload(t, receiving(t, policy, kept),
		uploadPart{field: "title", content: []byte("Holiday")},
		uploadPart{field: "photo", fileName: "beach.png", claimed: "application/octet-stream", content: pngStart},
		uploadPart{field: "keep", fileName: "sun.png", claimed: "image/png", content: pngStart},
		uploadPart{field: "logo", fileName: "logo.svg", claimed: "image/svg+xml", content: []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`)},
	)
	want := "Holiday|photo=beach.png:image/png:2,keep=sun.png:image/png:2,logo=logo.svg:image/svg+xml:1"
	if recorder.Code != http.StatusOK || recorder.Body.String() != want {
		t.Fatalf("status %d: %s", recorder.Code, recorder.Body)
	}
	nothingLeftIn(t, temporary)
	if content, err := os.ReadFile(kept); err != nil || !bytes.Equal(content, pngStart) {
		t.Errorf("the kept file holds %q, %v", content, err)
	}
}

func TestUploadsThePolicyRefusesAreTurnedDown(t *testing.T) {
	temporary := t.TempDir()
	policy := NewUploadPolicy().TemporaryFolder(temporary).MaximumFiles(2).MaximumFileSize(100).Accept(MediaTypePNG)
	handler := receiving(t, policy, "")
	for name, test := range map[string]struct {
		parts  []uploadPart
		status int
	}{
		"too large":      {[]uploadPart{{field: "photo", fileName: "big.png", claimed: "image/png", content: append(pngStart, make([]byte, 100)...)}}, http.StatusRequestEntityTooLarge},
		"too many":       {[]uploadPart{{field: "a", fileName: "a.png", content: pngStart}, {field: "b", fileName: "b.png", content: pngStart}, {field: "c", fileName: "c.png", content: pngStart}}, http.StatusUnprocessableEntity},
		"text as a png":  {[]uploadPart{{field: "photo", fileName: "fake.png", claimed: "image/png", content: []byte("just words")}}, http.StatusUnsupportedMediaType},
		"over the total": {[]uploadPart{{field: "title", content: bytes.Repeat([]byte("a"), 2<<20)}}, http.StatusRequestEntityTooLarge},
	} {
		if recorder := upload(t, handler, test.parts...); recorder.Code != test.status {
			t.Errorf("%s: status %d: %s", name, recorder.Code, recorder.Body)
		}
	}
	nothingLeftIn(t, temporary)
	request := httptest.NewRequest(http.MethodPost, "/upload", strings.NewReader("title=Holiday"))
	request.Header.Set(string(HeaderContentType), string(MediaTypeForm))
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusUnsupportedMediaType {
		t.Errorf("a plain form got %d", recorder.Code)
	}
}

func TestSniffingBelievesOnlyTextualClaimsForText(t *testing.T) {
	for _, test := range []struct {
		start   string
		claimed MediaType
		want    MediaType
	}{
		{`{"a":1}`, MediaTypeJSON, MediaTypeJSON},
		{"a,b\n1,2", "text/csv", "text/csv"},
		{"just words", MediaTypePNG, MediaTypePlainText},
		{"%PDF-1.7", MediaTypePlainText, MediaTypePDF},
	} {
		if got := sniffMediaType([]byte(test.start), test.claimed); got != test.want {
			t.Errorf("%q claimed as %s sniffed as %s, want %s", test.start, test.claimed, got, test.want)
		}
	}
}

func TestAFileUploadFollowsItsProgress(t *testing.T) {
	app := newApplication(UploadProgress())
	app.addRoute(MethodPost, "/upload", receiving(t, NewUploadPolicy().TemporaryFolder(t.TempDir()), ""))
	server := httptest.NewServer(app.handler())
	defer server.Close()

	stream := openStream(t, server, string(UploadProgressPath)+"?upload=holiday-1")
	if first := stream.next(t); first.data != `{"received":0,"total":0,"done":false,"succeeded":false}` {
		t.Fatalf("the stream began with %s", first.data)
	}
	body, contentType := multipartBody(t,
		uploadPart{field: UploadProgressField, content: []byte("holiday-1")},
		uploadPart{field: "photo", fileName: "beach.png", claimed: "image/png", content: append(pngStart, make([]byte, 200<<10)...)},
	)
	size := int64(body.Len())
	response, err := http.Post(server.URL+"/upload", contentType, body)
	if err != nil {
		t.Fatal(err)
	}
	io.Copy(io.Discard, response.Body)
	response.Body.Close()
	for {
		var report UploadProgressReport
		if err := json.Unmarshal([]byte(stream.next(t).data), &report); err != nil {
			t.Fatal(err)
		}
		if report.Total != size || report.Received > size {
			t.Fatalf("reported %+v of %d bytes", report, size)
		}
		if report.Done {
			if !report.Succeeded || report.Received != size {
				t.Errorf("the upload ended with %+v", report)
			}
			break
		}
	}
	for _, name := range []string{"", "has spaces", strings.Repeat("a", 65)} {
		if validUploadName(name) {
			t.Errorf("%q passed as an upload's name", name)
		}
	}
}
