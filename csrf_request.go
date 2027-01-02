package gomix

import (
	"bufio"
	"bytes"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"strings"
)

// multipartMemory is how much of a multipart form is held in memory when
// its token is not its first field; the rest waits in temporary files.
const multipartMemory = 32 << 20

// requestMediaType is the media type of request's body, without its
// parameters, or "" when it names none.
func requestMediaType(request *http.Request) MediaType {
	mediaType, _, err := mime.ParseMediaType(request.Header.Get(string(HeaderContentType)))
	if err != nil {
		return ""
	}
	return MediaType(mediaType)
}

// csrfTokenSent is the token request carries: in HeaderCSRFToken, or in
// CSRFTokenField of its body. The body is left for the handler to read
// as if nothing had: a form is parsed as the handler would parse it, and
// a multipart form whose token comes first, as gomix writes it, is read
// no further than the token, so a large upload is not held up.
func csrfTokenSent(writer http.ResponseWriter, request *http.Request) string {
	if token := request.Header.Get(string(HeaderCSRFToken)); token != "" {
		return token
	}
	switch requestMediaType(request) {
	case MediaTypeForm:
		request.Body = http.MaxBytesReader(writer, request.Body, bodyLimit)
		return request.PostFormValue(CSRFTokenField)
	case MediaTypeMultipartForm:
		return multipartToken(request)
	case MediaTypePlainText:
		return plainTextToken(request)
	}
	return ""
}

// multipartToken reads the token from the first field of a multipart
// form, and puts back what it read. A form whose first field is another
// is parsed whole.
func multipartToken(request *http.Request) string {
	_, parameters, _ := mime.ParseMediaType(request.Header.Get(string(HeaderContentType)))
	var consumed bytes.Buffer
	reader := multipart.NewReader(io.TeeReader(request.Body, &consumed), parameters["boundary"])
	part, err := reader.NextPart()
	token := ""
	first := err == nil && part.FormName() == CSRFTokenField
	if first {
		value, _ := io.ReadAll(io.LimitReader(part, 4*csrfSecretSize))
		token = string(value)
	}
	request.Body = restoredBody{Reader: io.MultiReader(bytes.NewReader(consumed.Bytes()), request.Body), Closer: request.Body}
	if first {
		return token
	}
	if err := request.ParseMultipartForm(multipartMemory); err != nil {
		return ""
	}
	return request.PostFormValue(CSRFTokenField)
}

// plainTextToken reads the token from a form sent as text, one field a
// line, and puts the body back.
func plainTextToken(request *http.Request) string {
	body, _ := io.ReadAll(io.LimitReader(request.Body, bodyLimit))
	request.Body = restoredBody{Reader: io.MultiReader(bytes.NewReader(body), request.Body), Closer: request.Body}
	lines := bufio.NewScanner(bytes.NewReader(body))
	for lines.Scan() {
		if value, found := strings.CutPrefix(lines.Text(), CSRFTokenField+"="); found {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

// restoredBody is a body read in part and put back: what was read, then
// the rest.
type restoredBody struct {
	io.Reader
	io.Closer
}
