package guide

// ferryStatus is where a ferry is on its crossing.
type ferryStatus int

// The statuses of a ferry.
const (
	ferryBoarding ferryStatus = iota
	ferryCrossing
	ferryArrived
	ferryCancelled
)

// ferry is a crossing of the timetable the Match example shows.
type ferry struct {
	name   string
	status ferryStatus
}

// marketStall is a stall of the market the Each examples list.
type marketStall struct {
	name  string
	open  bool
	sells string
}

func controlFlowIf() IsComponent {
	storm := true
	return Stack(
		If(storm, Alert(AlertTitle(Text("Storm warning: crossings may be late."))).StatusWarning()),
		Wrap(
			Text("The 9:30 ferry"),
			IfElse(storm, Badge(Text("Delayed")).PaletteOrange(), Badge(Text("On time")).PaletteGreen()),
		).Gap(2).AlignCenter(),
	).Gap(3)
}

func controlFlowEach() IsComponent {
	stalls := []marketStall{
		{"Bakery", true, "Bread from five in the morning"},
		{"Fishmonger", false, "The morning's catch"},
		{"Greengrocer", true, "Fruit and vegetables from the hills"},
	}
	return Stack(Each(stalls, func(stall marketStall, index int) IsComponent {
		return Card(CardBody(Wrap(
			Strong(Text(stall.name)),
			IfElse(stall.open, Badge(Text("open")), Badge(Text("closed")).VariantOutline()),
			Text(stall.sells),
		).Gap(2).AlignCenter())).VariantOutline()
	})).Gap(2)
}

func controlFlowEachEmpty() IsComponent {
	var stalls []marketStall
	return Stack(Each(stalls, func(stall marketStall, index int) IsComponent {
		return Text(stall.name)
	}).Empty(EmptyState(
		EmptyStateIndicator(RenderGlyph(GlyphSearch)),
		EmptyStateTitle(Text("No stall today")),
		EmptyStateDescription(Text("The market opens on Saturdays.")),
	)))
}

func controlFlowMatch() IsComponent {
	ferries := []ferry{{"The 9:30", ferryCrossing}, {"The 10:00", ferryBoarding}, {"The 8:00", ferryArrived}, {"The 11:00", ferryCancelled}}
	return Stack(Each(ferries, func(crossing ferry, index int) IsComponent {
		return Wrap(
			Text(crossing.name),
			Match(crossing.status,
				Case(ferryBoarding, Badge(Text("Boarding")).PaletteGreen()),
				Case(ferryCrossing, Badge(Text("Crossing")).PaletteBlue()),
				Case(ferryArrived, Badge(Text("Arrived")).VariantOutline()),
			).Otherwise(Badge(Text("Cancelled")).PaletteRed()),
		).Gap(2).AlignCenter()
	})).Gap(2)
}

func controlFlowRepeat() IsComponent {
	stars := 4
	return Stack(
		Stack(Repeat(3, func(index int) IsComponent { return Skeleton().Component().H(4) })).Gap(2),
		Wrap(Repeat(stars, func(index int) IsComponent { return Icon(LuStar()).SizeSm() })).Gap(1),
	).Gap(4)
}
