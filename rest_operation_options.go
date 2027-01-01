package gomix

// OperationOption describes an operation for the API's document and
// reference, given after its handler:
//
//	Post(ShelfRoute, addBook,
//		OperationSummary("Add a book"),
//		OperationAnswers(StatusCreated),
//		OperationProblems(StatusConflict),
//	)
type OperationOption func(operation *operation)

// OperationSummary says in a few words what the operation does.
func OperationSummary(summary string) OperationOption {
	return func(operation *operation) { operation.summary = summary }
}

// OperationDescription explains the operation at more length.
func OperationDescription(description string) OperationOption {
	return func(operation *operation) { operation.description = description }
}

// OperationTags tags the operation, besides its groups' tags.
func OperationTags(tags ...string) OperationOption {
	return func(operation *operation) { operation.tags = append(operation.tags, tags...) }
}

// OperationID names the operation for tools that generate clients. Left
// out, it is the handler's name.
func OperationID(identifier string) OperationOption {
	return func(operation *operation) { operation.identifier = identifier }
}

// OperationDeprecated marks the operation as one clients should stop using.
func OperationDeprecated() OperationOption {
	return func(operation *operation) { operation.deprecated = true }
}

// OperationAnswers is the status the operation answers with when it
// succeeds, such as StatusCreated. Left out, it is StatusOK, or
// StatusNoContent for an answer of Nothing.
func OperationAnswers(status StatusCode) OperationOption {
	return func(operation *operation) { operation.answers = status }
}

// OperationProblems are the problems the handler itself may return, such
// as StatusConflict. The problems gomix answers before the handler runs,
// such as a body that does not validate, are listed without it.
func OperationProblems(statuses ...StatusCode) OperationOption {
	return func(operation *operation) { operation.problems = append(operation.problems, statuses...) }
}
