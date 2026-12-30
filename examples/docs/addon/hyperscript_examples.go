package addon

import (
	"strconv"
	"time"
)

func hyperscriptMenu() IsComponent {
	menu := Card(CardBody(Stack(Span(Text("Timetables")), Span(Text("Fares")), Span(Text("Ferries"))).Gap(2))).VariantOutline()
	menu.Element().Hidden()
	toggle := Button(Text("Menu"), Icon(LuChevronDown())).VariantOutline()
	toggle.Element().Aria("expanded", "false")
	HyperScript(toggle).On(HyperScriptEventClick,
		HyperScriptToggle(HyperScriptAttribute(HyperScriptAttributeHidden)).On(HyperScriptElement(menu)),
		HyperScriptSet(HyperScriptAttribute(HyperScriptAttributeAriaExpanded), HyperScriptNot(HyperScriptElement(menu).Property(HyperScriptPropertyHidden))),
	)
	wrapper := Stack(toggle, menu).Gap(2).AlignStart()
	HyperScript(wrapper).On(HyperScriptListen(HyperScriptEventClick).Elsewhere(),
		HyperScriptAdd(HyperScriptAttribute(HyperScriptAttributeHidden)).To(HyperScriptElement(menu)),
		HyperScriptSet(HyperScriptAttribute(HyperScriptAttributeAriaExpanded).Of(HyperScriptElement(toggle)), HyperScriptBoolean(false)),
	)
	return wrapper
}

func hyperscriptSearch() IsComponent {
	searches := HyperScriptDomVariable()
	query := Input()
	query.Element().Aria("label", "Search the timetable")
	searched := Strong(Text("nothing yet"))
	sent := Badge(Text("0"))
	HyperScript(query).On(HyperScriptListen(HyperScriptEventInput).Debounced(400*time.Millisecond),
		HyperScriptIncrement(searches),
		HyperScriptSet(HyperScriptElement(searched).Property(HyperScriptPropertyTextContent), HyperScriptMe().Property(HyperScriptPropertyValue)),
	)
	HyperScript(sent).Live(HyperScriptSet(HyperScriptMe().Property(HyperScriptPropertyTextContent), searches))
	wrapper := Stack(
		query,
		Wrap(Text("Searched for:"), searched).Gap(2).AlignCenter(),
		Wrap(Text("Searches sent:"), sent).Gap(2).AlignCenter(),
	).Gap(3)
	HyperScript(wrapper).Init(HyperScriptSet(searches, HyperScriptNumber(0)))
	return wrapper
}

func hyperscriptTabs() IsComponent {
	times := []struct{ name, text string }{
		{"Morning", "Ferries leave every half hour from six."},
		{"Afternoon", "One ferry an hour, on the hour."},
		{"Evening", "The last ferry leaves at eleven."},
	}
	tabPanel := HyperScriptNewClass()
	tabs := Div().Element().Role("tablist").Style(CssFlex(), Gap(2))
	panels := Div().Element()
	for index, period := range times {
		panel := Card(CardBody(Text(period.text))).VariantOutline()
		panel.Element().Class(tabPanel.Name())
		panel.Element().Role("tabpanel")
		if index > 0 {
			panel.Element().Hidden()
		}
		tab := Button(Text(period.name)).VariantGhost()
		tab.Element().Role("tab")
		tab.Element().Aria("selected", strconv.FormatBool(index == 0))
		tab.Element().Style(AriaSelected(BgColor(TokenPaletteSurfaceSoft), TextColor(TokenPaletteInk)))
		HyperScript(tab).On(HyperScriptEventClick,
			HyperScriptTakeAttribute(HyperScriptAttributeAriaSelected).Valued("true").
				From(HyperScriptQuery(HyperScriptTagged(HyperScriptTagButton)).In(HyperScriptElement(tabs))).
				Leaving(HyperScriptWords("false")),
			HyperScriptHide(HyperScriptQuery(HyperScriptAnyElement().WithClass(tabPanel)).In(HyperScriptElement(panels))).With(HyperScriptVisibilityHidden),
			HyperScriptShow(HyperScriptElement(panel)).With(HyperScriptVisibilityHidden),
		)
		tabs.Children(tab)
		panels.Children(panel)
	}
	return Stack(tabs, panels).Gap(3)
}

func hyperscriptCountdown() IsComponent {
	shown := Badge(Text("Ready")).SizeLg()
	launch := Button(Icon(LuRocket()), Text("Launch"))
	HyperScript(launch).On(HyperScriptEventClick,
		HyperScriptAdd(HyperScriptAttribute(HyperScriptAttributeDisabled)),
		HyperScriptForEach(HyperScriptArray(HyperScriptNumber(3), HyperScriptNumber(2), HyperScriptNumber(1)), func(second HyperScriptValue, _ HyperScriptValue) []HyperScriptCommand {
			return []HyperScriptCommand{
				HyperScriptSet(HyperScriptElement(shown).Property(HyperScriptPropertyTextContent), second),
				HyperScriptWait(time.Second),
			}
		}),
		HyperScriptSet(HyperScriptElement(shown).Property(HyperScriptPropertyTextContent), HyperScriptWords("Lift-off!")),
		HyperScriptRemove(HyperScriptAttribute(HyperScriptAttributeDisabled)),
	)
	return Wrap(launch, shown).Gap(3).AlignCenter()
}

func hyperscriptMeasure() IsComponent {
	tips := []string{
		"Buy a return ticket: it costs less than two singles.",
		"The upper deck is quieter in the morning.",
		"Bicycles board first and leave last.",
	}
	card := Card(CardBody(Text("A ferry ticket"))).VariantOutline()
	said := P(Text("Choose what to do with the card."))
	saying := func(text HyperScriptExpression) HyperScriptCommand {
		return HyperScriptSet(HyperScriptElement(said).Property(HyperScriptPropertyTextContent), text)
	}
	measure := Button(Icon(LuRuler()), Text("Measure it")).VariantOutline()
	HyperScript(measure).On(HyperScriptEventClick,
		HyperScriptMeasure(HyperScriptElement(card)).Keeping(HyperScriptMeasureWidth, HyperScriptMeasureHeight),
		saying(HyperScriptTemplate(
			HyperScriptWords("The card is "), HyperScriptMeasured(HyperScriptMeasureWidth).As(HyperScriptConversionFixed(0)),
			HyperScriptWords(" by "), HyperScriptMeasured(HyperScriptMeasureHeight).As(HyperScriptConversionFixed(0)),
			HyperScriptWords(" pixels."),
		)),
	)
	fade := Button(Icon(LuSunDim()), Text("Fade it")).VariantOutline()
	HyperScript(fade).On(HyperScriptEventClick,
		HyperScriptTransition(HyperScriptTowards(HyperScriptStyleOpacity, HyperScriptNumber(0.2))).Of(HyperScriptElement(card)).Over(400*time.Millisecond),
		HyperScriptTransition(HyperScriptTowards(HyperScriptStyleOpacity, HyperScriptNumber(1))).Of(HyperScriptElement(card)).Over(400*time.Millisecond),
		saying(HyperScriptWords("Faded out, then back in.")),
	)
	tip := Button(Icon(LuLightbulb()), Text("Pick a tip")).VariantOutline()
	HyperScript(tip).On(HyperScriptEventClick,
		HyperScriptPickRandom(HyperScriptJson(tips)),
		saying(HyperScriptIt()),
	)
	return Stack(card, Wrap(measure, fade, tip).Gap(2), said).Gap(3)
}

func hyperscriptFetch() IsComponent {
	frame := Div().Element().Style(W(16), H(16))
	said := P(Text("The icon will be drawn here."))
	fetch := Button(Icon(LuDownload()), Text("Fetch the icon")).VariantOutline()
	HyperScript(fetch).On(HyperScriptEventClick,
		HyperScriptFetch(HyperScriptWords("/favicon.svg")).As(HyperScriptFetchText),
		HyperScriptPut(HyperScriptIt()).Into(HyperScriptElement(frame)),
		HyperScriptSet(HyperScriptElement(said).Property(HyperScriptPropertyTextContent), HyperScriptTemplate(
			HyperScriptWords("The site's icon is "), HyperScriptIt().Property(HyperScriptPropertyLength), HyperScriptWords(" characters of SVG."),
		)),
	)
	return Wrap(fetch, frame, said).Gap(3).AlignCenter()
}

// marketStall is a stall of the market the template example lists.
type marketStall struct {
	Name string `json:"name"`
	Open bool   `json:"open"`
}

func hyperscriptTemplate() IsComponent {
	stalls := []marketStall{{"Bakery", true}, {"Fishmonger", false}, {"Greengrocer", true}, {"Cheesemonger", false}}
	stallName := HyperScriptFieldName(func(stall *marketStall) any { return &stall.Name })
	stallOpen := HyperScriptFieldName(func(stall *marketStall) any { return &stall.Open })

	listing := HyperScriptNewTemplate()
	everyStall := listing.Parameter()
	onlyOpen := listing.Parameter()
	listing.Content(HyperScriptAround(Ul(),
		HyperScriptTemplateFor(everyStall, func(stall HyperScriptValue) []HyperScriptTemplatePart {
			return []HyperScriptTemplatePart{
				HyperScriptAround(Li(Text(HyperScriptInterpolate(stall.Property(stallName))+" ")),
					HyperScriptTemplateIf(stall.Property(stallOpen), HyperScriptMarkup(Badge(Text("open")))).
						Else(HyperScriptMarkup(Badge(Text("closed")).VariantOutline())),
				),
			}
		}).Where(func(stall HyperScriptValue) HyperScriptExpression {
			return HyperScriptNot(onlyOpen).Or(stall.Property(stallOpen))
		}).Else(HyperScriptMarkup(Li(Text("No stall is open.")))),
	))

	showingOnlyOpen := HyperScriptDomVariable()
	filter := Button(Icon(LuListFilter()), Text("Only open stalls")).VariantOutline()
	filter.Element().Aria("pressed", "false")
	filter.Element().Style(AriaPressed(BgColor(TokenPaletteSurfaceSoft)))
	HyperScript(filter).On(HyperScriptEventClick,
		HyperScriptSet(showingOnlyOpen, HyperScriptNot(showingOnlyOpen)),
		HyperScriptSet(HyperScriptAttribute(HyperScriptAttributeAriaPressed), showingOnlyOpen),
	)
	list := Div()
	HyperScript(list).Live(
		HyperScriptRender(listing, HyperScriptPassing(everyStall, HyperScriptJson(stalls)), HyperScriptPassing(onlyOpen, showingOnlyOpen)),
		HyperScriptPut(HyperScriptIt()).Into(HyperScriptMe()),
	)
	wrapper := Stack(listing, filter, list).Gap(3).AlignStart()
	HyperScript(wrapper).Init(HyperScriptSet(showingOnlyOpen, HyperScriptBoolean(false)))
	return wrapper
}

func hyperscriptComponent() IsComponent {
	stepper := HyperScriptNewComponent()
	start := stepper.Input()
	count := HyperScriptDomVariable()
	less := Button(Text("−")).VariantOutline()
	HyperScript(less).On(HyperScriptEventClick, HyperScriptDecrement(count))
	more := Button(Text("+")).VariantOutline()
	HyperScript(more).On(HyperScriptEventClick, HyperScriptIncrement(count))
	stepper.Content(HyperScriptAround(Div().Element().Style(CssFlex(), ItemsCenter(), Gap(3)),
		HyperScriptMarkup(less),
		HyperScriptMarkup(Badge(Text(HyperScriptInterpolate(count))).SizeLg()),
		HyperScriptMarkup(more),
		HyperScriptSlot(),
	))
	HyperScript(stepper).Init(HyperScriptSet(count, start))
	return Stack(
		stepper,
		stepper.Use([]HyperScriptInputValue{start.Given(HyperScriptNumber(1))}, Text("adults")),
		stepper.Use([]HyperScriptInputValue{start.Given(HyperScriptNumber(2))}, Text("bicycles")),
	).Gap(3)
}

func hyperscriptBehavior() IsComponent {
	removable := HyperScriptNewBehavior(0)
	chips := Wrap().Gap(2)
	for _, name := range []string{"Tea", "Coffee", "Cocoa", "Lemonade"} {
		chip := Button(Text(name), Icon(LuX())).VariantOutline().SizeSm()
		chip.Element().Aria("label", "Remove "+name)
		HyperScript(chip).Install(removable)
		chips.Element().Children(chip)
	}
	return Stack(
		HyperScriptDefinitions(removable.Define(HyperScriptOn(HyperScriptEventClick,
			HyperScriptTransition(HyperScriptTowards(HyperScriptStyleOpacity, HyperScriptNumber(0))).Over(200*time.Millisecond),
			HyperScriptRemove(HyperScriptMe()),
		))),
		chips,
	).Gap(3)
}

func hyperscriptWorker() IsComponent {
	counter := HyperScriptNewWorker()
	countPrimes := HyperScriptNewFunction(1)
	limit := countPrimes.Parameter(0)
	found, candidate, divisor, prime := HyperScriptLocalVariable(), HyperScriptLocalVariable(), HyperScriptLocalVariable(), HyperScriptLocalVariable()
	definitions := HyperScriptDefinitions(counter.Define(nil, countPrimes.Def(
		HyperScriptSet(found, HyperScriptNumber(0)),
		HyperScriptSet(candidate, HyperScriptNumber(2)),
		HyperScriptRepeatWhile(candidate.IsAtMost(limit),
			HyperScriptSet(divisor, HyperScriptNumber(2)),
			HyperScriptSet(prime, HyperScriptBoolean(true)),
			HyperScriptRepeatWhile(divisor.Times(divisor).IsAtMost(candidate),
				HyperScriptIf(candidate.Modulo(divisor).Equals(HyperScriptNumber(0)), HyperScriptSet(prime, HyperScriptBoolean(false)), HyperScriptBreak()),
				HyperScriptIncrement(divisor),
			),
			HyperScriptIf(prime, HyperScriptIncrement(found)),
			HyperScriptIncrement(candidate),
		),
		HyperScriptReturn(found),
	)))
	said := P(Text("Nothing counted yet."))
	saying := func(text HyperScriptExpression) HyperScriptCommand {
		return HyperScriptSet(HyperScriptElement(said).Property(HyperScriptPropertyTextContent), text)
	}
	count := Button(Icon(LuCpu()), Text("Count the primes below 20,000")).VariantOutline()
	HyperScript(count).On(HyperScriptEventClick,
		HyperScriptAdd(HyperScriptAttribute(HyperScriptAttributeDisabled)),
		saying(HyperScriptWords("Counting in the worker…")),
		saying(HyperScriptTemplate(HyperScriptWords("There are "), counter.Call(countPrimes, HyperScriptNumber(20000)), HyperScriptWords(" primes below 20,000."))),
		HyperScriptRemove(HyperScriptAttribute(HyperScriptAttributeDisabled)),
	)
	return Stack(definitions, count, said).Gap(3).AlignStart()
}
