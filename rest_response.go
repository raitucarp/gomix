package gomix

import (
	"encoding/json"
	"log"
	"net/http"
)

// Nothing is the body of a request that sends none, such as a GET, and the
// answer of a response that has none, such as NoContent.
type Nothing struct{}

// Response is what an API handler answers: a status, headers, and Answer,
// the value sent back. A handler makes one with JSON, Created, Accepted,
// PlainText, NoContent or SeeOther, then adds to it:
//
//	return Created(book).Location(BookRoute.Href(BookAddress{ID: book.ID})), nil
type Response[Answer any] struct {
	status  StatusCode
	answer  Answer
	header  http.Header
	cookies []*http.Cookie
	// encode writes the answer as the body, with its media type; nil
	// sends no body.
	encode func(answer Answer) ([]byte, MediaType, error)
}

// JSON answers with answer in JSON and StatusOK.
func JSON[Answer any](answer Answer) *Response[Answer] {
	return &Response[Answer]{status: StatusOK, answer: answer, encode: encodeJSON[Answer]}
}

// Created answers that the request made answer, in JSON, with
// StatusCreated. Location says where the new resource lives.
func Created[Answer any](answer Answer) *Response[Answer] {
	return JSON(answer).Status(StatusCreated)
}

// Accepted answers that the request will be done later, with answer in
// JSON, such as where to follow it, and StatusAccepted.
func Accepted[Answer any](answer Answer) *Response[Answer] {
	return JSON(answer).Status(StatusAccepted)
}

// PlainText answers with text and StatusOK.
func PlainText(text string) *Response[string] {
	return &Response[string]{status: StatusOK, answer: text, encode: encodePlainText}
}

// NoContent answers that the request was done and there is nothing to
// send back, with StatusNoContent.
func NoContent() *Response[Nothing] {
	return &Response[Nothing]{status: StatusNoContent}
}

// SeeOther sends the client to address with StatusSeeOther, the way to
// answer a form: reloading the page it lands on does not send the form
// again.
func SeeOther(address string) *Response[Nothing] {
	return (&Response[Nothing]{status: StatusSeeOther}).Location(address)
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

// Cookie sets a cookie with the response.
func (response *Response[Answer]) Cookie(cookie *http.Cookie) *Response[Answer] {
	response.cookies = append(response.cookies, cookie)
	return response
}

// write sends the response.
func (response *Response[Answer]) write(writer http.ResponseWriter) {
	var body []byte
	var mediaType MediaType
	if _, isNothing := any(response.answer).(Nothing); !isNothing && response.encode != nil && response.status.carriesBody() {
		var err error
		body, mediaType, err = response.encode(response.answer)
		if err != nil {
			problemOf(err).write(writer)
			return
		}
	}
	header := writer.Header()
	for name, values := range response.header {
		header[name] = values
	}
	for _, cookie := range response.cookies {
		http.SetCookie(writer, cookie)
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

// encodeJSON writes answer as JSON.
func encodeJSON[Answer any](answer Answer) ([]byte, MediaType, error) {
	body, err := json.Marshal(answer)
	return body, MediaTypeJSON, err
}

// encodePlainText writes text as it is.
func encodePlainText(text string) ([]byte, MediaType, error) {
	return []byte(text), MediaTypePlainText + inUnicode, nil
}

// inUnicode follows a media type of text to say it is written in UTF-8.
const inUnicode = "; charset=utf-8"
