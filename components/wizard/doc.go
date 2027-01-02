// Package wizard splits a struct form into steps, with a review before it
// is sent, and needs no JavaScript.
//
// Every step is a plain form post. The page carries the answers of the
// other steps as hidden inputs and the current step as one more, so the
// server rebuilds the whole state from each post: Read fills the struct,
// follows the button that was pressed, and checks the step being left.
// Back, the step links of the review and the review itself skip the
// browser's checks; Next and Submit keep them.
//
//	order := Order{}
//	checkout := wizard.New(
//		struct_form.For(&order).Action("/checkout"),
//		wizard.StepText("Contact", &order.Name, &order.Email),
//		wizard.StepText("Shipping", &order.Street, &order.City),
//	)
//	if request.Method == http.MethodPost {
//		request.ParseForm()
//		checkout.Read(request.PostForm, language)
//		if checkout.Finished() {
//			save(order)
//		}
//	}
//	return checkout.Render()
package wizard

//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
