package addon

import "time"

// The live examples of the htmx page. The site is static, so each fetches
// the greeting page and keeps one part of it with Select; IgnoreTitle
// keeps the fetched page's title out of this one.

func htmxFetch() IsComponent {
	load := labelledButton("Load the greeting")
	Htmx(load).
		Get(htmxGreetingPath).
		Select("#" + htmxGreetingId).
		Target("#" + htmxResultId).
		IgnoreTitle()
	result := panel(demoRecipe.Part(Span(Text("Nothing loaded yet.")).Element(), demoMarker))
	result.Id(htmxResultId)
	return row(load, result)
}

func htmxSwapStyles() IsComponent {
	appendItem := Htmx(labelledButton("Append")).
		Get(htmxGreetingPath).
		Select(htmxItemSelector).
		Target("#" + htmxListId).
		SwapBeforeEnd().
		IgnoreTitle()
	prependItem := Htmx(labelledButton("Prepend")).
		Get(htmxGreetingPath).
		Select(htmxItemSelector).
		Target("#" + htmxListId).
		SwapAfterBegin().
		IgnoreTitle()
	replaceItems := Htmx(labelledButton("Replace all")).
		Get(htmxGreetingPath).
		Select(htmxItemSelector).
		Target("#" + htmxListId).
		SwapInnerHTML().
		IgnoreTitle()
	list := Ul(demoRecipe.Part(Li(Text("The list's first item")).Element(), demoValue)).Element()
	list.Id(htmxListId).Style(CssFlex(), FlexCol(), Gap(2), WFull())
	return Div(row(appendItem, prependItem, replaceItems), list).Element().
		Style(CssFlex(), FlexCol(), Gap(4))
}

func htmxDelete() IsComponent {
	card := func(name string) *HtmlElement {
		remove := Htmx(labelledButton("Remove")).
			Get(htmxGreetingPath).
			Target(HtmxClosest("li")).
			SwapDelete().
			IgnoreTitle()
		return Li(row(Span(Text(name)), remove)).Element()
	}
	return Ul(card("First card"), card("Second card"), card("Third card")).Element().
		Style(CssFlex(), FlexCol(), Gap(2))
}

func htmxHover() IsComponent {
	target := panel(Text("Point at this panel to load the greeting into it."))
	Htmx(target).
		Get(htmxGreetingPath).
		Select("#" + htmxGreetingId).
		TriggerWith(HtmxOn(HtmxMouseEnter).Once()).
		IgnoreTitle()
	return row(target)
}

func htmxTyping() IsComponent {
	field := textField("Type, then pause")
	Htmx(field).
		Get(htmxGreetingPath).
		Select("#" + htmxGreetingId).
		Target("#" + htmxTypedId).
		TriggerWith(HtmxOn(HtmxKeyUp).Changed().Delay(500 * time.Millisecond)).
		IgnoreTitle()
	typed := panel(Text("The greeting arrives half a second after you stop typing."))
	typed.Id(htmxTypedId)
	return row(field, typed)
}

func htmxFeedback() IsComponent {
	load := labelledButton("Load, after asking")
	Htmx(load).
		Get(htmxGreetingPath).
		Select("#" + htmxGreetingId).
		Target("#" + htmxFeedbackId).
		Confirm("Load the greeting?").
		Indicator("#" + htmxSpinnerId).
		DisabledElementThis().
		SwapDelay(time.Second).
		IgnoreTitle()
	spinner := readout("Loading…").Class("htmx-indicator")
	spinner.Id(htmxSpinnerId)
	result := panel(Text("Nothing loaded yet."))
	result.Id(htmxFeedbackId)
	return row(load, spinner, result)
}
