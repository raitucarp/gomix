package gomix

import (
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"reflect"

	"github.com/raitucarp/gomix/i18n"
	"github.com/raitucarp/gomix/validation"
)

// bodyLimit is the most a request body may hold, 1 MiB; a larger one is
// answered with StatusContentTooLarge.
const bodyLimit = 1 << 20

// validated is a body that checks itself once read, after its validate
// tags pass: a non-nil error turns the request down with
// StatusUnprocessableContent, with a field for each of validation.Errors
// it returns, or with the status of a Problem it returns.
type validated interface {
	Validate() error
}

// readBody reads the request's body into Body, in one of formats or from a
// form, then checks it by its validate tags and its Validate method. A
// Nothing body is not read.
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
	var unreadable validation.Errors
	if format, found := formatReading(formats, MediaType(mediaType)); found {
		problem = readFormatted(request.Body, format, &body)
	} else if MediaType(mediaType) == MediaTypeForm || MediaType(mediaType) == MediaTypeMultipartForm {
		unreadable, problem = readForm(request, &body)
	} else {
		problem = NewProblem(StatusUnsupportedMediaType,
			fmt.Sprintf("Send the body as %s or %s.", mediaTypes(formats), MediaTypeForm))
	}
	if problem != nil {
		return body, problem
	}
	failures, err := checkBody(&body, unreadable)
	if len(failures) > 0 {
		return body, fieldsProblem(request, failures)
	}
	if err != nil {
		if problem, isProblem := errors.AsType[*Problem](err); isProblem {
			return body, problem
		}
		return body, Unprocessable(err.Error()).Because(err)
	}
	return body, nil
}

// checkBody checks body, a pointer, once read: its fields that could not
// be read, then its validate tags, then its Validate method, if the rest
// pass. It gives the fields that failed, or the error Validate returned
// that names no field.
func checkBody(body any, unreadable validation.Errors) (validation.Errors, error) {
	failures := unreadable
	for _, failure := range validation.Check(body) {
		if _, failed := failures.For(failure.Field); !failed {
			failures = append(failures, failure)
		}
	}
	if len(failures) > 0 {
		return failures, nil
	}
	check, checks := body.(validated)
	if !checks {
		return nil, nil
	}
	err := check.Validate()
	if fields, named := errors.AsType[validation.Errors](err); named {
		return fields, nil
	}
	if field, named := errors.AsType[validation.FieldError](err); named {
		return validation.Errors{field}, nil
	}
	return nil, err
}

// fieldsProblem turns a request down for failures, each said in the
// language the request accepts.
func fieldsProblem(request *http.Request, failures validation.Errors) *Problem {
	language := i18n.Match(request.Header.Get(string(HeaderAcceptLanguage)), validation.Messages.Catalog().Languages())
	problem := Unprocessable("Some fields do not hold what they should.").Because(failures)
	for _, failure := range failures {
		problem.Field(failure.Field, failure.Message.In(language))
	}
	return problem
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
// field they hold with a form tag, and gives the fields whose text could
// not be read:
//
//	type NewBook struct {
//		Title string `form:"title" json:"title"`
//	}
func readForm(request *http.Request, body any) (validation.Errors, *Problem) {
	// ParseMultipartForm hides why a form that is not multipart failed,
	// such as being too large, so such a form is parsed on its own.
	var err error
	if requestMediaType(request) == MediaTypeMultipartForm {
		err = request.ParseMultipartForm(bodyLimit)
	} else {
		err = request.ParseForm()
	}
	if err != nil {
		if _, tooLarge := errors.AsType[*http.MaxBytesError](err); tooLarge {
			return nil, NewProblem(StatusContentTooLarge, "The body is larger than the API takes.")
		}
		return nil, BadRequest("The form could not be read.").Because(err)
	}
	value := reflect.ValueOf(body).Elem()
	if value.Kind() != reflect.Struct {
		return nil, NewProblem(StatusUnsupportedMediaType, fmt.Sprintf("Send the body as %s.", MediaTypeJSON))
	}
	var unreadable validation.Errors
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
			unreadable = append(unreadable, validation.Unreadable(name))
		}
	}
	return unreadable, nil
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
