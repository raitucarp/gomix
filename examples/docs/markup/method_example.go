package markup

// methodExample is one call of an element method: the code, and the
// function that runs that same code.
type methodExample struct {
	Source string
	Make   func() IsElement
}
