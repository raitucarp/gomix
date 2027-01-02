package gomix

import (
	"log"
	"net/http"
)

// Nothing is the body of a request that sends none, such as a GET, and the
// answer of a response that has none, such as NoContent.
type Nothing struct{}

// Response is what an API handler answers: a status, headers, and Answer,
// the value sent back. A handler makes one with OK, JSON, Created,
// Accepted, PlainText, NoContent or SeeOther, then adds to it:
//
//	return Created(book).Location(BookRoute.Href(BookAddress{ID: book.ID})), nil
type Response[Answer any] struct {
	status  StatusCode
	answer  Answer
	header  http.Header
	cookies []*http.Cookie
	// written is how the answer becomes the body.
	written answerWriting
}

// answerWriting is how a response writes its answer.
type answerWriting int

const (
	// negotiated writes the answer in the format the request accepts.
	negotiated answerWriting = iota
	// inJSON writes the answer in JSON, whatever the request accepts.
	inJSON
	// asText writes the answer, a string, as it is.
	asText
	// unwritten sends no body.
	unwritten
)

// OK answers with answer and StatusOK, in the format the request's Accept
// header prefers of those the API speaks: JSON unless BodyFormats names
// others.
func OK[Answer any](answer Answer) *Response[Answer] {
	return &Response[Answer]{status: StatusOK, answer: answer}
}

// JSON answers with answer in JSON and StatusOK, whatever formats the API
// speaks.
func JSON[Answer any](answer Answer) *Response[Answer] {
	return &Response[Answer]{status: StatusOK, answer: answer, written: inJSON}
}

// Created answers that the request made answer, with StatusCreated, in the
// format the request prefers. Location says where the new resource lives.
func Created[Answer any](answer Answer) *Response[Answer] {
	return OK(answer).Status(StatusCreated)
}

// Accepted answers that the request will be done later, with answer, such
// as where to follow it, and StatusAccepted, in the format the request
// prefers.
func Accepted[Answer any](answer Answer) *Response[Answer] {
	return OK(answer).Status(StatusAccepted)
}

// PlainText answers with text and StatusOK.
func PlainText(text string) *Response[string] {
	return &Response[string]{status: StatusOK, answer: text, written: asText}
}

// NoContent answers that the request was done and there is nothing to
// send back, with StatusNoContent.
func NoContent() *Response[Nothing] {
	return &Response[Nothing]{status: StatusNoContent, written: unwritten}
}

// SeeOther sends the client to address with StatusSeeOther, the way to
// answer a form: reloading the page it lands on does not send the form
// again.
func SeeOther(address string) *Response[Nothing] {
	return (&Response[Nothing]{status: StatusSeeOther, written: unwritten}).Location(address)
}

// Status sets the response's status.
func (response *Response[Answer]) Status(status StatusCode) *Response[Answer] {
	response.status = status
	return response
}

// Header sets a header of the response.
func (response *Response[Answer]) Header(name HeaderName, value string) *Response[Answer] {
	if response.header == nil {
		response.header = http.Header{}
	}
	response.header.Set(string(name), value)
	return response
}

// Location says where the resource the response is about lives.
func (response *Response[Answer]) Location(address string) *Response[Answer] {
	return response.Header(HeaderLocation, address)
}

// Cookie sets a cookie with the response, as Go's net/http holds it;
// SetCookie takes one built with Cookie.
func (response *Response[Answer]) Cookie(cookie *http.Cookie) *Response[Answer] {
	response.cookies = append(response.cookies, cookie)
	return response
}

// SetCookie sets a cookie built with Cookie with the response:
//
//	return NoContent().SetCookie(Cookie("theme").Value("dark").MaximumAge(year)), nil
func (response *Response[Answer]) SetCookie(cookie *ResponseCookie) *Response[Answer] {
	return response.Cookie(cookie.HTTPCookie())
}

// write sends the response, its answer in the format the request accepts
// of formats.
func (response *Response[Answer]) write(writer http.ResponseWriter, request *http.Request, formats []BodyFormat) {
	body, mediaType, problem := response.body(request, formats)
	if problem != nil {
		problem.write(writer)
		return
	}
	header := writer.Header()
	for name, values := range response.header {
		header[name] = values
	}
	for _, cookie := range response.cookies {
		http.SetCookie(writer, cookie)
	}
	if response.written == negotiated && len(formats) > 1 {
		header.Add(string(HeaderVary), string(HeaderAccept))
	}
	if body != nil {
		header.Set(string(HeaderContentType), string(mediaType))
	}
	writer.WriteHeader(int(response.status))
	if body != nil {
		if _, err := writer.Write(body); err != nil {
			log.Printf("gomix: write a response: %v", err)
		}
	}
}

// body is the answer written as the response's body, with its media type,
// or nil when the response has none.
func (response *Response[Answer]) body(request *http.Request, formats []BodyFormat) ([]byte, MediaType, *Problem) {
	if _, isNothing := any(response.answer).(Nothing); isNothing || response.written == unwritten || !response.status.carriesBody() {
		return nil, "", nil
	}
	if response.written == asText {
		return []byte(any(response.answer).(string)), MediaTypePlainText + inUnicode, nil
	}
	format := JSONFormat()
	if response.written == negotiated {
		accepted, found := negotiate(request.Header.Get(string(HeaderAccept)), formats)
		if !found {
			return nil, "", NewProblem(StatusNotAcceptable, "This address answers in "+mediaTypes(formats)+".")
		}
		format = accepted
	}
	body, err := format.Encode(response.answer)
	if err != nil {
		return nil, "", problemOf(err)
	}
	return body, format.MediaType, nil
}

// inUnicode follows a media type of text to say it is written in UTF-8.
const inUnicode = "; charset=utf-8"
