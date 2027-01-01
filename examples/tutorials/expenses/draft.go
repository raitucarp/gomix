package expenses

import (
	"net/http"
	"strings"
	"time"
	"unicode/utf8"
)

// Draft is what the form sent, as typed, with a problem for each field
// that has one, and the expense it makes when it has none.
type Draft struct {
	Description, Amount, Spent, Category string
	DescriptionProblem, AmountProblem    string
	SpentProblem, CategoryProblem        string
	Expense                              Expense
}

// Valid reports whether the draft has no problem.
func (draft Draft) Valid() bool {
	return draft.DescriptionProblem == "" && draft.AmountProblem == "" && draft.SpentProblem == "" && draft.CategoryProblem == ""
}

// The limits of the form's fields.
const (
	longestDescription = 80
	largestAmount      = Cents(1_000_000)
	dayLayout          = "2006-01-02"
)

// readDraft checks each field the form sent and, when all are good, makes
// the expense.
func readDraft(request *http.Request) Draft {
	draft := Draft{
		Description: strings.TrimSpace(request.FormValue(descriptionField)),
		Amount:      strings.TrimSpace(request.FormValue(amountField)),
		Spent:       strings.TrimSpace(request.FormValue(spentField)),
		Category:    request.FormValue(categoryField),
	}
	switch {
	case draft.Description == "":
		draft.DescriptionProblem = "Say what the money went on."
	case utf8.RuneCountInString(draft.Description) > longestDescription:
		draft.DescriptionProblem = "Keep it to a few words."
	}
	amount, err := parseAmount(draft.Amount)
	switch {
	case err != nil:
		draft.AmountProblem = "Write an amount in euros, such as 12.50."
	case amount == 0 || amount > largestAmount:
		draft.AmountProblem = "Write an amount above nothing and up to " + largestAmount.String() + "."
	}
	spent, err := time.Parse(dayLayout, draft.Spent)
	if err != nil {
		draft.SpentProblem = "Choose the day the money was spent."
	}
	category, known := categoryNamed(draft.Category)
	if !known {
		draft.CategoryProblem = "Choose a category."
	}
	if draft.Valid() {
		draft.Expense = Expense{Spent: spent, Description: draft.Description, Category: category, Amount: amount}
	}
	return draft
}
