package gomix

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/andybalholm/brotli"
	"github.com/klauspost/compress/zstd"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

func TestNegotiateEncodingPicksThePreferredAccepted(t *testing.T) {
	cases := map[string]ContentEncoding{
		"gzip, deflate, br, zstd": EncodingZstandard,
		"gzip, br":                EncodingBrotli,
		"gzip":                    EncodingGzip,
		"br;q=0, gzip;q=0.5":      EncodingGzip,
		"*":                       EncodingZstandard,
		"*, zstd;q=0":             EncodingBrotli,
		"identity":                "",
		"":                        "",
	}
	for accept, want := range cases {
		if got := negotiateEncoding(accept, defaultEncodings); got != want {
			t.Errorf("%q chose %q, want %q", accept, got, want)
		}
	}
}

// decompress reads body back from encoding.
func decompress(t *testing.T, encoding string, body []byte) string {
	t.Helper()
	var reader io.Reader
	switch ContentEncoding(encoding) {
	case EncodingGzip:
		gzipReader, err := gzip.NewReader(bytes.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		reader = gzipReader
	case EncodingBrotli:
		reader = brotli.NewReader(bytes.NewReader(body))
	case EncodingZstandard:
		decoder, err := zstd.NewReader(bytes.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		defer decoder.Close()
		reader = decoder
	default:
		return string(body)
	}
	plain, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("%s: %v", encoding, err)
	}
	return string(plain)
}

// longPage is a page well over the compression minimum.
var longPage = strings.Repeat("A paragraph that repeats itself. ", 200)

func compressedApp() http.Handler {
	return AppHandler(
		Compression(),
		Sessions(SessionSecrets(testSecret)),
		Web(
			PageAt("/", PageComponent(func(page *Page) components.IsComponent {
				visitsKey.Put(page, 1)
				return element.Text(longPage)
			})),
			PageAt("/short", textPage("short")),
			Assets(fstest.MapFS{"picture.png": {Data: []byte(longPage)}}),
		),
	)
}

func TestAPageIsCompressedWithTheEncodingTheClientTakes(t *testing.T) {
	handler := compressedApp()
	for _, encoding := range []string{"zstd", "br", "gzip"} {
		request := httptest.NewRequest(http.MethodGet, "/", nil)
		request.Header.Set("Accept-Encoding", encoding)
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		if got := recorder.Header().Get("Content-Encoding"); got != encoding {
			t.Errorf("Content-Encoding = %q, want %q", got, encoding)
			continue
		}
		if !strings.Contains(recorder.Header().Get("Vary"), "Accept-Encoding") {
			t.Errorf("%s: no Vary", encoding)
		}
		if recorder.Body.Len() >= len(longPage) {
			t.Errorf("%s: %d bytes is no smaller", encoding, recorder.Body.Len())
		}
		if !strings.Contains(decompress(t, encoding, recorder.Body.Bytes()), strings.TrimSpace(longPage)) {
			t.Errorf("%s: the page did not survive", encoding)
		}
		if len(recorder.Result().Cookies()) != 1 {
			t.Errorf("%s: the session cookie was lost", encoding)
		}
	}
}

func TestWhatIsNotWorthCompressingIsSentAsItIs(t *testing.T) {
	handler := compressedApp()
	cases := map[string]string{
		"/short":       "gzip, br",
		"/picture.png": "gzip, br",
		"/":            "",
	}
	for path, accept := range cases {
		request := httptest.NewRequest(http.MethodGet, path, nil)
		if accept != "" {
			request.Header.Set("Accept-Encoding", accept)
		}
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		if encoding := recorder.Header().Get("Content-Encoding"); encoding != "" {
			t.Errorf("%s was sent as %s", path, encoding)
		}
		if recorder.Body.Len() == 0 {
			t.Errorf("%s lost its body", path)
		}
	}
}

func TestAStreamIsFlushedUncompressed(t *testing.T) {
	layer := compressionLayer(compressionSettings{encodings: defaultEncodings, minimum: 1})
	server := httptest.NewServer(layer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", string(MediaTypeEventStream))
		writer.Write([]byte("data: one\n\n"))
		http.NewResponseController(writer).Flush()
	})))
	defer server.Close()
	request, _ := http.NewRequest(http.MethodGet, server.URL, nil)
	request.Header.Set("Accept-Encoding", "gzip")
	response, err := http.DefaultTransport.RoundTrip(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	body, _ := io.ReadAll(response.Body)
	if response.Header.Get("Content-Encoding") != "" || string(body) != "data: one\n\n" {
		t.Errorf("the stream came as %q: %q", response.Header.Get("Content-Encoding"), body)
	}
}

func TestAStaticBuildWritesPrecompressedFilesThatAssetsServe(t *testing.T) {
	directory := t.TempDir()
	App(Static(directory), Compression(), Web(PageAt("/", PageComponent(func(page *Page) components.IsComponent {
		return element.Text(longPage)
	}))))
	for _, extension := range []string{".br", ".gz", ".zst"} {
		if _, err := os.Stat(filepath.Join(directory, "index.html"+extension)); err != nil {
			t.Errorf("no index.html%s: %v", extension, err)
		}
	}
	page, _ := os.ReadFile(filepath.Join(directory, "index.html"))
	brotliPage, _ := os.ReadFile(filepath.Join(directory, "index.html.br"))
	files := fstest.MapFS{"site/index.html": {Data: page}, "site/index.html.br": {Data: brotliPage}}
	handler := AppHandler(Web(Assets(files)))
	request := httptest.NewRequest(http.MethodGet, "/site/index.html", nil)
	request.Header.Set("Accept-Encoding", "gzip, br")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Header().Get("Content-Encoding") != "br" || !strings.HasPrefix(recorder.Header().Get("Content-Type"), "text/html") {
		t.Fatalf("the asset came as %q, %q", recorder.Header().Get("Content-Encoding"), recorder.Header().Get("Content-Type"))
	}
	if decompress(t, "br", recorder.Body.Bytes()) != string(page) {
		t.Error("the precompressed page differs from the page")
	}
	request = httptest.NewRequest(http.MethodGet, "/site/index.html", nil)
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Header().Get("Content-Encoding") != "" || recorder.Body.String() != string(page) {
		t.Error("a client that takes no encoding got a compressed page")
	}
}

func TestASocketOpensThroughEveryLayer(t *testing.T) {
	server := serve(t, Compression(), Sessions(SessionSecrets(testSecret)), CSRFProtection(), WebSocket(SocketAt(roomSocketRoute, echo)))
	header := http.Header{}
	header.Set("Accept-Encoding", "gzip, br")
	connection, _, err := dial(t, server, "/ws/rooms/3", header)
	if err != nil {
		t.Fatal(err)
	}
	sendJSON(t, connection, chatMessage{Text: "through"})
	if event := receiveEvent(t, connection); event != (chatEvent{Room: 3, Text: "through"}) {
		t.Errorf("event %+v", event)
	}
}
