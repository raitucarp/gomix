package gomix

import (
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"reflect"
)

// bodyLimit is the most a request body may hold, 1 MiB; a larger one is
// answered with StatusContentTooLarge.
const bodyLimit = 1 << 20

// validated is a body that checks itself once read: a non-nil error turns
// the request down with StatusUnprocessableContent, or with the status of
// a Problem it returns.
type validated interface {
	Validate() error
}

// readBody reads the request's body into Body, in one of formats or from a
// form, then checks it. A Nothing body is not read.
func readBody[Body any](writer http.ResponseWriter, request *http.Request, formats []BodyFormat) (Body, *Problem) {
	var body Body
	if _, isNothing := any(body).(Nothing); isNothing {
		return body, nil
	}
	if request.Body == nil || request.Body == http.NoBody || request.ContentLength == 0 {
		return body, BadRequest("The request needs a body.")
	}
	request.Body = http.MaxBytesReader(writer, request.Body, bodyLimit)
	mediaType, _, err := mime.ParseMediaType(request.Header.Get(string(HeaderContentType)))
	if err != nil {
		mediaType = ""
	}
	var problem *Problem
	if format, found := formatReading(formats, MediaType(mediaType)); found {
		problem = readFormatted(request.Body, format, &body)
	} else if MediaType(mediaType) == MediaTypeForm || MediaType(mediaType) == MediaTypeMultipartForm {
		problem = readForm(request, &body)
	} else {
		problem = NewProblem(StatusUnsupportedMediaType,
			fmt.Sprintf("Send the body as %s or %s.", mediaTypes(formats), MediaTypeForm))
	}
	if problem != nil {
		return body, problem
	}
	if check, checks := any(&body).(validated); checks {
		if err := check.Validate(); err != nil {
			if problem, isProblem := errors.AsType[*Problem](err); isProblem {
				return body, problem
			}
			return body, Unprocessable(err.Error()).Because(err)
		}
	}
	return body, nil
}

// formatReading is the format of formats that reads a body sent as
// mediaType.
func formatReading(formats []BodyFormat, mediaType MediaType) (BodyFormat, bool) {
	for _, format := range formats {
		if format.reads(mediaType) {
			return format, true
		}
	}
	return BodyFormat{}, false
}

// readFormatted decodes a body in format into body.
func readFormatted(from io.Reader, format BodyFormat, body any) *Problem {
	data, err := io.ReadAll(from)
	if _, tooLarge := errors.AsType[*http.MaxBytesError](err); tooLarge {
		return NewProblem(StatusContentTooLarge, "The body is larger than the API takes.")
	}
	if err != nil {
		return BadRequest("The body could not be read.").Because(err)
	}
	if err := format.Decode(data, body); err != nil {
		return BadRequest(fmt.Sprintf("The body is not %s the API can read: %v", format.MediaType, err)).Because(err)
	}
	return nil
}

// readForm decodes a form body into body, whose fields say which form
// field they hold with a form tag:
//
//	type NewBook struct {
//		Title string `form:"title" json:"title"`
//	}
func readForm(request *http.Request, body any) *Problem {
	if err := request.ParseMultipartForm(bodyLimit); err != nil && !errors.Is(err, http.ErrNotMultipart) {
		if _, tooLarge := errors.AsType[*http.MaxBytesError](err); tooLarge {
			return NewProblem(StatusContentTooLarge, "The body is larger than the API takes.")
		}
		return BadRequest("The form could not be read.").Because(err)
	}
	value := reflect.ValueOf(body).Elem()
	if value.Kind() != reflect.Struct {
		return NewProblem(StatusUnsupportedMediaType, fmt.Sprintf("Send the body as %s.", MediaTypeJSON))
	}
	problem := Unprocessable("Some fields of the form do not hold what they should.")
	for _, field := range reflect.VisibleFields(value.Type()) {
		name, tagged := field.Tag.Lookup("form")
		if !field.IsExported() || !tagged || name == "" || name == "-" {
			continue
		}
		texts, given := request.PostForm[name]
		if !given {
			continue
		}
		item := value.FieldByIndex(field.Index)
		if !holdsValue(item.Type(), true) {
			continue
		}
		if err := readFormField(texts, item); err != nil {
			problem.Field(name, err.Error())
		}
	}
	if len(problem.Fields) > 0 {
		return problem
	}
	return nil
}

// readFormField reads the texts of a form field into item: each text for a
// slice, the first for anything else.
func readFormField(texts []string, item reflect.Value) error {
	if item.Kind() == reflect.Slice && !isText(item.Type()) {
		items := reflect.MakeSlice(item.Type(), len(texts), len(texts))
		for index, text := range texts {
			if err := parseValue(text, items.Index(index)); err != nil {
				return err
			}
		}
		item.Set(items)
		return nil
	}
	return parseValue(texts[0], item)
}
