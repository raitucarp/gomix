package component

func init() {
	Register(ComponentPage{
		Name:        "ApiReference",
		Summary:     "An API's OpenAPI document as a page: its operations, their parameters, bodies and answers, and the schemas they use.",
		AlsoKnownAs: []string{"API documentation", "OpenAPI viewer", "Swagger UI", "Redoc"},
		Examples: []Demonstration{
			Demonstrate("An app's own API", bookshopReference),
		},
		Parts: []AnatomyPart{
			Anatomy("ApiReference", "div", "Holds the document's header, the list of operations, the operations by tag, and the schemas."),
			Anatomy("Header", "header", "The API's title, version and description."),
			Anatomy("Contents", "nav", "A link to each operation, with its method."),
			Anatomy("Operation", "article", "An operation's method and path, what it is for, its parameters, body and responses."),
			Anatomy("Fields", "dl", "Parameters, media types, responses or properties: each name, then its type and notes."),
		},
		Accessibility: []string{
			"Each operation is an article under a heading of its group, so a screen reader can move from one to the next by heading.",
			"The list of operations is a labelled navigation region, and every link leads to the operation's own heading.",
			"A method or status is written out in its badge, so its colour only repeats what the text says.",
		},
	})
}

// ReferenceBook is a book, as the reference example's API answers it.
type ReferenceBook struct {
	ID      int      `json:"id"`
	Title   string   `json:"title"`
	Authors []string `json:"authors"`
	Rating  *float64 `json:"rating,omitempty"`
}

// NewReferenceBook is what a client sends to add a book.
type NewReferenceBook struct {
	Title   string   `json:"title" form:"title"`
	Authors []string `json:"authors" form:"author"`
}

// ReferenceBookAddress is the address of a book.
type ReferenceBookAddress struct {
	ID int `route:"id"`
}

// ReferenceShelfAddress is the address of the shelf, with how many books
// to list.
type ReferenceShelfAddress struct {
	Limit int `query:"limit"`
}

var (
	ReferenceBookRoute  = NewRoute[ReferenceBookAddress]("/api/books/{id}")
	ReferenceShelfRoute = NewRoute[ReferenceShelfAddress]("/api/books")
)

func listReferenceBooks(request Request[ReferenceShelfAddress, Nothing]) (*Response[[]ReferenceBook], error) {
	return OK([]ReferenceBook{}), nil
}

func addReferenceBook(request Request[ReferenceShelfAddress, NewReferenceBook]) (*Response[ReferenceBook], error) {
	return Created(ReferenceBook{Title: request.Body.Title, Authors: request.Body.Authors}), nil
}

func showReferenceBook(request Request[ReferenceBookAddress, Nothing]) (*Response[ReferenceBook], error) {
	return OK(ReferenceBook{ID: request.Address.ID}), nil
}

func bookshopReference() IsComponent {
	return ApiReference(OpenAPIDocumentOf(RestAPI(
		APITitle("Bookshop"),
		APIVersion("1.0.0"),
		APIDescription("Books on the shelf, and who wrote them."),
		GroupTags("Books"),
		Get(ReferenceShelfRoute, listReferenceBooks, OperationSummary("List the books")),
		Post(ReferenceShelfRoute, addReferenceBook, OperationSummary("Add a book"), OperationAnswers(StatusCreated)),
		Get(ReferenceBookRoute, showReferenceBook, OperationSummary("Show a book")),
	)))
}
