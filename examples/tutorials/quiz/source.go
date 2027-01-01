package quiz

import "embed"

// Source is the tutorial's own code, which the documentation quotes.
//
//go:embed doc.go question.go questions.go quiz_routes.go carried_answers.go progress_steps.go question_page.go score.go result_page.go start_page.go layout.go routes.go cmd/quiz/main.go
var Source embed.FS
