package landing

// Plan is one pricing plan.
type Plan struct {
	Name   string
	Price  string
	Points []string
	// Featured marks the plan most visitors should choose.
	Featured bool
}

// plans are the prices on offer.
var plans = []Plan{
	{Name: "Personal", Price: "Free", Points: []string{"Unlimited tasks", "Notes and reminders", "One device"}},
	{Name: "Pro", Price: "€6 a month", Points: []string{"Everything in Personal", "All your devices", "Offline mode"}, Featured: true},
	{Name: "Team", Price: "€12 a seat", Points: []string{"Everything in Pro", "Shared projects", "Priority support"}},
}

// pricing shows the plans side by side; the featured plan stands out in
// the page's palette.
func pricing() IsComponent {
	cards := Div().Element().Style(gridStyle...)
	for _, plan := range plans {
		cards.Children(PlanCard(plan))
	}
	return Section(
		H2(Text("Simple pricing")).Element().Style(headingStyle...),
		cards,
	).Element().Id("pricing").Style(sectionStyle...)
}

// PlanCard shows one plan.
func PlanCard(plan Plan) IsComponent {
	points := Ul().Element().Style(planPoints...)
	for _, point := range plan.Points {
		points.Children(Li(Text(point)))
	}
	card := planStyle
	if plan.Featured {
		card = featuredPlan
	}
	return Div(
		H3(Text(plan.Name)).Element().Style(planName...),
		P(Text(plan.Price)).Element().Style(planPrice...),
		points,
		A(Text("Choose "+plan.Name)).Href("#").Element().Style(primaryLink...),
	).Element().Style(card...)
}
