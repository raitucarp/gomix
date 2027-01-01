package gomix

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
)

// Problem is a request an API could not answer, reported the way RFC 9457
// describes: a status, a title, and what went wrong. It is an error, so a
// handler returns it as one:
//
//	return nil, NotFound("No book has that number")
//
// An error that is not a Problem becomes a StatusInternalServerError
// problem whose detail says nothing of the error, which goes to the log.
type Problem struct {
	// Type is the address of a page that explains this kind of problem.
	// Left empty, the problem is its status and nothing more.
	Type string `json:"type,omitempty"`
	// Title is a short summary of this kind of problem, the status's
	// reason phrase unless a handler sets another.
	Title  string     `json:"title"`
	Status StatusCode `json:"status"`
	// Detail explains this occurrence of the problem to the person
	// reading it.
	Detail string `json:"detail,omitempty"`
	// Instance is the address of this occurrence of the problem.
	Instance string `json:"instance,omitempty"`
	// Fields are the parts of the request that were wrong, one entry for
	// each.
	Fields []FieldProblem `json:"errors,omitempty"`

	cause error
}

// FieldProblem is a part of a request that was wrong: which field, and why.
type FieldProblem struct {
	Field  string `json:"field"`
	Detail string `json:"detail"`
}

// NewProblem reports a problem with status, explained by detail.
func NewProblem(status StatusCode, detail string) *Problem {
	return &Problem{Title: status.Text(), Status: status, Detail: detail}
}

// BadRequest reports a request the API cannot read.
func BadRequest(detail string) *Problem { return NewProblem(StatusBadRequest, detail) }

// Unauthorized reports a request that needs the client to say who it is.
func Unauthorized(detail string) *Problem { return NewProblem(StatusUnauthorized, detail) }

// Forbidden reports a request the client may not make.
func Forbidden(detail string) *Problem { return NewProblem(StatusForbidden, detail) }

// NotFound reports that nothing is at the address.
func NotFound(detail string) *Problem { return NewProblem(StatusNotFound, detail) }

// Conflict reports a request that clashes with the resource as it is,
// such as adding a name that is taken.
func Conflict(detail string) *Problem { return NewProblem(StatusConflict, detail) }

// Gone reports a resource that was at the address and is no more.
func Gone(detail string) *Problem { return NewProblem(StatusGone, detail) }

// Unprocessable reports a request the API can read but not accept, such as
// a form with a field left empty. Field says which fields were wrong.
func Unprocessable(detail string) *Problem {
	return NewProblem(StatusUnprocessableContent, detail)
}

// TooManyRequests reports a client that asked too often.
func TooManyRequests(detail string) *Problem {
	return NewProblem(StatusTooManyRequests, detail)
}

// Field adds a part of the request that was wrong, and why.
func (problem *Problem) Field(field string, detail string) *Problem {
	problem.Fields = append(problem.Fields, FieldProblem{Field: field, Detail: detail})
	return problem
}

// Because keeps the error that caused the problem, for the log and for
// errors.Is; the response does not show it.
func (problem *Problem) Because(cause error) *Problem {
	problem.cause = cause
	return problem
}

// Error is the problem's title and detail.
func (problem *Problem) Error() string {
	if problem.Detail == "" {
		return problem.Title
	}
	return problem.Title + ": " + problem.Detail
}

// Unwrap is the error that caused the problem, if it was given.
func (problem *Problem) Unwrap() error {
	return problem.cause
}

// problemOf is the problem err reports. An error that is no Problem is
// logged and answered with a StatusInternalServerError that hides it.
func problemOf(err error) *Problem {
	if problem, isProblem := errors.AsType[*Problem](err); isProblem {
		if problem.Title == "" {
			problem.Title = problem.Status.Text()
		}
		return problem
	}
	log.Printf("gomix: %v", err)
	return NewProblem(StatusInternalServerError, "")
}

// ServeHTTP answers the request with the problem, so middleware can turn
// a request down with one:
//
//	Unauthorized("Sign in first.").ServeHTTP(writer, request)
func (problem *Problem) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	problem.write(writer)
}

// write sends the problem as the response, in JSON.
func (problem *Problem) write(writer http.ResponseWriter) {
	body, err := json.Marshal(problem)
	if err != nil {
		log.Printf("gomix: write a problem: %v", err)
		problem = NewProblem(StatusInternalServerError, "")
		body, _ = json.Marshal(problem)
	}
	writer.Header().Set(string(HeaderContentType), string(MediaTypeProblemJSON))
	writer.WriteHeader(int(problem.Status))
	writer.Write(body)
}
