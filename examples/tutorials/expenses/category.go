package expenses

// Category is what an expense was for.
type Category string

// The categories an expense can have.
const (
	Groceries Category = "Groceries"
	Transport Category = "Transport"
	Home      Category = "Home"
	Leisure   Category = "Leisure"
	Health    Category = "Health"
)

// categories are every category, in the order the form and the charts
// list them.
var categories = []Category{Groceries, Transport, Home, Leisure, Health}

// categoryNamed finds the category written as text, as the form sends it.
func categoryNamed(text string) (Category, bool) {
	for _, category := range categories {
		if string(category) == text {
			return category, true
		}
	}
	return "", false
}
