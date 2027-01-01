package guide

func init() {
	Register(DocumentationPage{
		Section: Guides,
		Order:   17,
		Slug:    "rest-api",
		Title:   "REST APIs",
		Summary: "An API beside your pages: typed routes, handlers that return values, bodies checked before they reach you, problems reported the standard way, and an OpenAPI document written from your types.",
		Content: restAPI,
	})
}

func restAPI() IsComponent {
	return Content(
		Headline("REST APIs"),
		Lead("RestAPI declares an API as Web declares pages: each operation is a method at a typed route, answered by a handler that takes a typed request and returns a typed response. The app serves the API and its pages together."),

		Subheading("Declaring an API"),
		Paragraph("An API's routes are the typed routes pages use, so the address's variables and query string are a struct, and links to it come from Href. Get, Post, Put, Patch and Delete each take a route and a handler."),
		CodeListing(restAPIAppSnippet),

		Subheading("Handlers"),
		Paragraph("A handler takes a Request and returns a Response and an error, the way Go functions do. Its types say everything: Request[BookAddress, Nothing] is a request to a BookAddress that sends no body, and *Response[Book] answers with a book. Get reads them from the handler, so you never write them twice, and returning the wrong kind of answer does not compile."),
		CodeListing(restAPIHandlerSnippet),
		Bullets(
			"A path variable that does not fit its field, such as /api/books/dune for an int, answers 404 Not Found before the handler runs.",
			"A query parameter that does not fit answers 400 Bad Request; one that is missing leaves its field at zero.",
			"GET operations answer HEAD too, without the body.",
		),

		Subheading("Bodies"),
		Paragraph("The second type of a Request is its body. gomix reads it from JSON, or from a form with form tags, into that type, then calls its Validate method if it has one, all before the handler runs. A body that is missing, is not JSON, is of a kind the API does not read, or is larger than 1 MiB is turned down with the right status."),
		CodeListing(restAPIBodySnippet),

		Subheading("Responses"),
		Paragraph("A Response is a value, so a handler builds it and returns it, and a test can look at it. Each starts from the status it usually has, and Status, Header, Location and Cookie add to it. OK, Created and Accepted answer in the format the client asks for; JSON always answers in JSON."),
		CodeListing(restAPIResponsesSnippet),

		Subheading("Problems"),
		Paragraph("When a request cannot be answered, the handler returns a Problem as its error: NotFound, BadRequest, Unauthorized, Forbidden, Conflict, Gone, Unprocessable, TooManyRequests, or NewProblem with any status. It is sent as application/problem+json, the format of RFC 9457, with Field naming each part of the request that was wrong."),
		CodeListing(restAPIProblemSnippet),
		Paragraph("Any other error is answered with 500 Internal Server Error and a problem that says nothing of it, so a database's message never reaches the client; the error goes to the log. Because keeps the error behind a Problem, for the log and errors.Is."),

		Subheading("Formats"),
		Paragraph("An API reads and writes JSON unless BodyFormats says otherwise. With more than one, each answer is written in the format the request's Accept header prefers, weighing its q values, and says Vary: Accept so caches keep each apart. A request that accepts none of them is answered with 406 Not Acceptable. A body is read in any of the formats, by its Content-Type; JSONFormat also reads types such as application/merge-patch+json, and XMLFormat reads text/xml."),
		CodeListing(restAPIFormatsSnippet),

		Subheading("Groups and middleware"),
		Paragraph("Middleware is what net/http calls it: a function that wraps a handler. UseMiddleware wraps every operation of its group, the first listed outermost, and OperationGroup makes a group of its own inside another, whose middleware runs inside the outer group's. GroupTags tags every operation in the group, for the OpenAPI document. A middleware turns a request down by writing a Problem, which is an http.Handler too."),
		CodeListing(restAPIGroupSnippet),

		Subheading("Describing operations"),
		Paragraph("Options after the handler say what an operation is for, for the OpenAPI document and the reference page. OperationAnswers names the status it answers with when it succeeds, and OperationProblems the problems it may report, beside those gomix adds from its types."),
		CodeListing(restAPIOptionsSnippet),

		Subheading("The OpenAPI document"),
		Paragraph("OpenAPIAt serves the API's OpenAPI 3.1 document, written from the handlers' types: each route's variables and query parameters, each body and answer as JSON Schema, read from the json tags as encoding/json reads them, and the problems each operation can report, such as 404 for an address with variables and 415 for a body. Tools read it to generate clients, tests and documentation. ApiReferencePageAt draws the same document as a page, in the page's language, so the reference is always the API as it is."),
		CodeListing(restAPIOpenAPISnippet),
		Bullets(
			"A named struct becomes a schema of its own, referred to by name; a pointer may also be null, and a field with omitempty or omitzero may be left out.",
			"time.Time is a date-time string, []byte is base64, and a type that marshals itself as text is a string.",
			"An operation is named by OperationID, else by its handler's function name, else by its method and path.",
		),

		Subheading("The rest of the request"),
		Paragraph("A Request also gives its headers by typed name, its cookies and its context, which ends when the client goes away. Request returns the request as net/http holds it, for anything else."),
		CodeListing(restAPIRequestSnippet),
		Bullets(
			"Method, StatusCode, HeaderName and MediaType name HTTP's words as typed constants: MethodPost, StatusCreated, HeaderLocation, MediaTypeJSON.",
			"A request with a method the address does not take is answered with 405 Method Not Allowed and an Allow header listing the ones it does.",
		),

		Subheading("Testing"),
		Paragraph("AppHandler builds the app without starting a server, so a test sends it requests with net/http/httptest."),
		CodeListing(restAPITestSnippet),

		Subheading("The server"),
		Paragraph("A Server carries the app's requests to what answers them: the operations, and the pages, fragments and files beside them. StandardServer, built on the patterns of Go's http.ServeMux, is the default. ServeWith puts another in its place, such as an adapter for a router you already use: it routes each path with Handle, with MethodAny for pages, which take every method, and the not-found page with Otherwise, and makes each path variable readable with the request's PathValue."),
		CodeListing(restAPIServerSnippet),
		Paragraph("The standard server takes variables as {name}, a variable with a pattern of its own such as {id:[0-9]+}, and a last {name:.+} for the rest of the path. A static build leaves the API out, since an API answers requests as they come."),
	)
}
