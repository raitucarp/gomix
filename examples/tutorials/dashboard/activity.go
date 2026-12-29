package dashboard

import "time"

// activityPath is where the server answers htmx with a fresh activity list.
const activityPath = FragmentPath("/fragments/activity")

// activityPanel shows the latest activity, and a button that asks the
// server for a fresh list and swaps it in, without reloading the page.
func activityPanel() IsComponent {
	refresh := Htmx(Button(Text("Refresh")).Type(ButtonTypeButton).Element().Style(buttonStyle...)).
		Get(string(activityPath)).
		Target("#activity")
	return Div(
		Div(activityList(time.Now())).Element().Id("activity"),
		refresh,
	)
}

// activityFragment is what the server sends back to the Refresh button.
func activityFragment(fragment *Fragment) IsComponent {
	return activityList(time.Now())
}

// activityList is the latest activity, as of now, styled by its recipe.
func activityList(now time.Time) *HtmlElement {
	updated := activityRecipe.Part(Small(Text("Updated at "+now.Format("15:04:05"))).Element(), activityTime)
	return activityRecipe.Part(Ul(
		Li(Text("Grace Hopper's order #1041 was shipped.")),
		Li(Text("Alan Turing was refunded €42.00.")),
		Li(updated),
	).Element(), RootPart)
}
