// Package pricing renders the plans a product sells, side by side, with
// one plan highlighted and, if prices depend on it, a switch between
// paying monthly and yearly.
//
// Each plan has a name, a description, its prices, the features it
// includes and an action. The switch is a group of radio buttons the
// server writes; the page's stylesheet shows the prices of the period
// chosen, so it works without a script.
//
//	Pricing(
//		PricingPlan(Text("Personal")).Price(Text("Free"), Text("for ever")).
//			Features(Text("Unlimited tasks"), Text("One device")).
//			Action(Button(Text("Start")).VariantOutline()),
//		PricingPlan(Text("Pro")).
//			PriceFor(PricingPeriodMonthly, Text("€6"), Text("a month")).
//			PriceFor(PricingPeriodYearly, Text("€60"), Text("a year")).
//			Features(Text("Everything in Personal"), Text("All your devices")).
//			Action(Button(Text("Choose Pro"))).
//			Highlighted(Text("Most popular")),
//	).Switch("billing", Text("Billing period"),
//		PricingPeriodOption(PricingPeriodMonthly, Text("Monthly")),
//		PricingPeriodOption(PricingPeriodYearly, Text("Yearly")),
//	)
package pricing

//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
