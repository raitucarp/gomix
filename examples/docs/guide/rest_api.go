package guide

func init() {
	Register(DocumentationPage{
		Section: Guides,
		Order:   17,
		Slug:    "rest-api",
		Title:   "REST APIs",
		Summary: "An API beside your pages: typed routes, handlers that return JSON, bodies checked before they reach you, and problems reported the standard way.",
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
		Paragraph("A Response is a value, so a handler builds it and returns it, and a test can look at it. Each starts from the status it usually has, and Status, Header, Location and Cookie add to it."),
		CodeListing(restAPIResponsesSnippet),

		Subheading("Problems"),
		Paragraph("When a request cannot be answered, the handler returns a Problem as its error: NotFound, BadRequest, Unauthorized, Forbidden, Conflict, Gone, Unprocessable, TooManyRequests, or NewProblem with any status. It is sent as application/problem+json, the format of RFC 9457, with Field naming each part of the request that was wrong."),
		CodeListing(restAPIProblemSnippet),
		Paragraph("Any other error is answered with 500 Internal Server Error and a problem that says nothing of it, so a database's message never reaches the client; the error goes to the log. Because keeps the error behind a Problem, for the log and errors.Is."),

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
		Paragraph("A Server carries the app's requests to what answers them. StandardServer, built on the patterns of Go's http.ServeMux, is the default, and routes every request no operation matches to the pages. ServeWith puts another in its place, such as an adapter for a router you already use: it routes each operation with Handle and the pages with Otherwise, and makes each path variable readable with the request's PathValue."),
		CodeListing(restAPIServerSnippet),
		Paragraph("The standard server takes variables as {name}, and a last {name:.+} for the rest of the path. A variable with a pattern of its own, such as {id:[0-9]+}, needs a server that matches patterns. A static build leaves the API out, since an API answers requests as they come."),
	)
}
