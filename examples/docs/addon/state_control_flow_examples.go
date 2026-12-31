package addon

// basketItem is something the basket example's shopper picks. Id tells
// items apart, so the list keys them by it.
type basketItem struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}

// basketProduce is what the market sells in the basket example.
var basketProduce = []basketItem{{1, "Apples"}, {2, "Bread"}, {3, "Cheese"}, {4, "Olives"}}

func stateBasket() IsComponent {
	basket := StateList(basketProduce[1])
	itemName := func(item *basketItem) any { return &item.Name }
	itemId := func(item *basketItem) any { return &item.Id }

	var choices []IsComponent
	for _, produce := range basketProduce {
		choice := Button(Text(produce.Name)).VariantOutline()
		choice.Element().Style(AriaPressed(BgColor(TokenPaletteSurfaceSoft)))
		choices = append(choices, State(choice).
			OnClick(basket.Toggle(produce)).
			Follows(HyperScriptSet(HyperScriptAttribute(HyperScriptAttributeAriaPressed), basket.Includes(produce))))
	}

	list := State(Ul().Element().Style(basketListStyle...)).Lists(basket.Each(func(item StateListed[basketItem]) IsComponent {
		return Li(
			Text(item.Text(itemName)),
			State(Button(Icon(LuX()), Span(Text("Remove "+item.Text(itemName))).Element().Style(SrOnly())).VariantGhost().SizeSm()).
				OnClick(item.Remove()),
		).Element().Style(basketItemStyle...)
	}).KeyedBy(itemId).Empty(Li(Text("The basket is empty.")).Element().Style(basketItemStyle...)))

	return State(Stack(
		Wrap(choices...).Gap(2),
		Card(CardBody(list)).VariantOutline(),
		Wrap(Text("In the basket:"), State(Badge().SizeLg()).Shows(basket.Count())).Gap(2).AlignCenter(),
	).Gap(3)).Holds(basket)
}

// basketListStyle lays out the basket's list without bullets.
var basketListStyle = []ApplyProp{ListNone(), CssP(0), M(0), CssFlex(), FlexCol(), Gap(1)}

// basketItemStyle puts an item's name and its button on one line.
var basketItemStyle = []ApplyProp{CssFlex(), ItemsCenter(), JustifyBetween(), MinH(9)}

// crossingStatus is where the ferry of the status board is.
type crossingStatus string

// The statuses of the ferry.
const (
	crossingBoarding  crossingStatus = "boarding"
	crossingAtSea     crossingStatus = "at sea"
	crossingArrived   crossingStatus = "arrived"
	crossingCancelled crossingStatus = "cancelled"
)

func stateFerryBoard() IsComponent {
	status := StateChoice(crossingBoarding)
	statuses := []struct {
		status crossingStatus
		label  string
	}{{crossingBoarding, "Boarding"}, {crossingAtSea, "At sea"}, {crossingArrived, "Arrived"}, {crossingCancelled, "Cancelled"}}

	var choices []IsComponent
	for _, each := range statuses {
		choice := Button(Text(each.label)).VariantOutline().SizeSm()
		choice.Element().Style(AriaPressed(BgColor(TokenPaletteSurfaceSoft)))
		choices = append(choices, State(choice).
			OnClick(status.Set(each.status)).
			Follows(HyperScriptSet(HyperScriptAttribute(HyperScriptAttributeAriaPressed), status.Is(each.status))))
	}

	board := Box()
	board.Element().Aria("live", "polite")
	State(board).Matches(status.Cases(
		StateCase(crossingBoarding, Alert(AlertTitle(Text("The 9:30 to the island is boarding at gate 2."))).StatusInfo()),
		StateCase(crossingAtSea, Alert(AlertTitle(Text("The 9:30 left on time and is at sea."))).StatusNeutral()),
		StateCase(crossingArrived, Alert(AlertTitle(Text("The 9:30 has arrived on the island."))).StatusSuccess()),
	).Otherwise(Alert(AlertTitle(Text("The 9:30 is cancelled. The next ferry leaves at 11:00."))).StatusError()))

	return State(Stack(Wrap(choices...).Gap(2), board).Gap(3)).Holds(status)
}

func stateTimetable() IsComponent {
	shown := StateFlag(false)
	departures := []struct{ time, harbour string }{
		{"6:15", "The island"}, {"7:40", "Old harbour"}, {"9:30", "The island"},
		{"11:00", "The island"}, {"13:20", "Old harbour"}, {"17:45", "The island"},
	}
	var rows []IsComponent
	for _, departure := range departures {
		rows = append(rows, Wrap(Strong(Text(departure.time)), Text(departure.harbour)).Gap(3))
	}
	return State(Stack(
		State(Button(Text("Full timetable")).VariantOutline()).
			OnClick(shown.Toggle()).
			Follows(HyperScriptSet(HyperScriptAttribute(HyperScriptAttributeAriaExpanded), shown)),
		State(Box(Card(CardBody(Stack(rows...).Gap(1))).VariantOutline())).RendersWhen(shown),
	).Gap(3).AlignStart()).Holds(shown)
}
