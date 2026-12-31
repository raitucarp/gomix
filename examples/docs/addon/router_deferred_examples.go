package addon

// Where the router page's deferred examples load from. The static site
// writes a fragment at each of the first two; nothing is served at the
// third, so the part that loads from it fails.
const (
	routerReviewsAddress   = "/addons/router/reviews/"
	routerTimetableAddress = "/addons/router/timetable/"
	routerWithdrawnAddress = "/addons/router/withdrawn/"
)

func init() {
	RegisterWebParameters(
		FragmentAt(routerReviewsAddress, FragmentComponent(func(*Fragment) IsComponent { return routerReviews() })),
		FragmentAt(routerTimetableAddress, FragmentComponent(func(*Fragment) IsComponent { return routerTimetable() })),
	)
}

// routerReview is a review of the harbour café, which a fragment serves.
type routerReview struct {
	stars int
	text  string
}

// routerReviews is the fragment the reviews example loads.
func routerReviews() IsComponent {
	reviews := []routerReview{
		{5, "The best fish soup on the coast, and a view of every ferry."},
		{4, "Busy at noon, but the bread is baked that morning."},
		{5, "Warm, kind and quick, even with a queue out of the door."},
	}
	return Stack(Each(reviews, func(review routerReview, index int) IsComponent {
		return Card(CardBody(Stack(
			Wrap(Repeat(review.stars, func(index int) IsComponent { return Icon(LuStar()).SizeSm() })).Gap(1),
			Text(review.text),
		).Gap(2))).VariantOutline()
	})).Gap(2)
}

// routerTimetable is the fragment the timetable example loads.
func routerTimetable() IsComponent {
	departures := []struct{ time, harbour string }{
		{"6:15", "The island"}, {"9:30", "The island"}, {"13:20", "Old harbour"}, {"17:45", "The island"},
	}
	return Card(CardBody(Stack(Each(departures, func(departure struct{ time, harbour string }, index int) IsComponent {
		return Wrap(Strong(Text(departure.time)), Text(departure.harbour)).Gap(3)
	})).Gap(1))).VariantOutline()
}

// routerReviewsPending is the shape of the reviews while they load.
func routerReviewsPending() IsComponent {
	return Stack(Repeat(3, func(index int) IsComponent { return Skeleton().Component().H(16) })).Gap(2)
}

func routerDeferredReviews() IsComponent {
	return RouterDeferred(routerReviewsAddress).
		Pending(routerReviewsPending()).
		Failed(Alert(AlertTitle(Text("The reviews could not load."))).StatusError())
}

func routerDeferredTimetable() IsComponent {
	return RouterDeferred(routerTimetableAddress).
		Pending(Button(Icon(LuClock()), Text("Show today's timetable")).VariantOutline()).
		Failed(Alert(AlertTitle(Text("The timetable could not load."))).StatusError()).
		OnIntent()
}

func routerDeferredWithdrawn() IsComponent {
	return RouterDeferred(routerWithdrawnAddress).
		Pending(routerReviewsPending()).
		Failed(Alert(
			AlertTitle(Text("The harbour news could not load.")),
			AlertDescription(Text("The rest of the page works. Try again later.")),
		).StatusError()).
		OnSight()
}
