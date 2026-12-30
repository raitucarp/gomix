package addon

// hyperscriptGroup is a card of the hyperscript page's list of every
// function: what the functions are for, and their names.
type hyperscriptGroup struct {
	title, text string
	names       []string
}

var hyperscriptGroups = []hyperscriptGroup{
	{"Features", "What a script does, and when.", []string{
		"On", "Init", "Live", "When", "Bind", "Install", "HyperScriptInitImmediately", "HyperScriptDeclare", "HyperScriptJavaScript", "Catch", "Finally",
	}},
	{"Events", "Which events a handler answers.", []string{
		"HyperScriptListen", "Every", "Once", "Taking", "Filter", "Count", "CountBetween", "CountFrom", "From", "Elsewhere", "Within", "Debounced", "Throttled", "Or", "Queue",
		"HyperScriptNewEvent", "HyperScriptMutation", "HyperScriptIntersection", "HyperScriptEventResize", "HyperScriptEventHyperscriptReady",
	}},
	{"Changing elements", "Classes, attributes, styles, content and values.", []string{
		"HyperScriptAdd", "HyperScriptRemove", "HyperScriptAppend", "HyperScriptToggle", "HyperScriptToggleBetween", "HyperScriptToggleStyle", "HyperScriptToggleValue",
		"HyperScriptTake", "HyperScriptTakeAttribute", "HyperScriptPut", "HyperScriptSet", "HyperScriptSetOn", "HyperScriptDefault", "HyperScriptSwap",
		"HyperScriptIncrement", "HyperScriptDecrement", "HyperScriptStyles", "HyperScriptStyleNames",
	}},
	{"Showing and moving", "What the reader sees, and where.", []string{
		"HyperScriptShow", "HyperScriptHide", "HyperScriptTransition", "HyperScriptTowards", "HyperScriptStartViewTransition", "HyperScriptScrollTo", "HyperScriptScrollBy",
		"HyperScriptMeasure", "HyperScriptMeasured", "HyperScriptMorph", "HyperScriptEmpty", "HyperScriptFocus", "HyperScriptBlur", "HyperScriptSelectText",
		"HyperScriptReset", "HyperScriptOpen", "HyperScriptClose", "HyperScriptOpenFullscreen", "HyperScriptCloseFullscreen",
	}},
	{"Control flow", "Choosing, repeating and stopping.", []string{
		"HyperScriptIf", "ElseIf", "Else", "HyperScriptForEach", "HyperScriptRepeatEach", "HyperScriptRepeatWhile", "HyperScriptRepeatUntil", "HyperScriptRepeatUntilEvent",
		"HyperScriptRepeatTimes", "HyperScriptRepeatForever", "HyperScriptRepeatThenWhile", "HyperScriptRepeatThenUntil", "HyperScriptBreak", "HyperScriptContinue",
		"HyperScriptReturn", "HyperScriptExit", "HyperScriptThrow", "HyperScriptHalt", "HyperScriptHaltDefault", "HyperScriptHaltBubbling", "HyperScriptHaltEvent", "HyperScriptTell",
	}},
	{"Waiting and talking", "Time, events, the network and the reader.", []string{
		"HyperScriptWait", "HyperScriptWaitFor", "OrTimeout", "HyperScriptSettle", "HyperScriptSend", "Detail", "HyperScriptFetch", "HyperScriptGoTo", "HyperScriptGoBack",
		"HyperScriptCall", "HyperScriptGet", "HyperScriptLog", "HyperScriptBeep", "HyperScriptMake", "HyperScriptMakeElement", "HyperScriptAsk", "HyperScriptAnswer",
		"HyperScriptAnswerChoosing", "HyperScriptSpeak", "HyperScriptJavaScriptCommand", "HyperScriptBreakpoint",
	}},
	{"Picking", "Part of a list, of text, or of a match.", []string{
		"HyperScriptPickFirst", "HyperScriptPickLast", "HyperScriptPickRandom", "HyperScriptPickRandomCount", "HyperScriptPickItem", "HyperScriptPickItems",
		"HyperScriptPickCharacters", "HyperScriptPickMatch", "HyperScriptPickMatches", "HyperScriptRangeStart", "HyperScriptRangeEnd",
	}},
	{"Values", "Go values written as hyperscript.", []string{
		"HyperScriptWords", "HyperScriptTemplate", "HyperScriptNumber", "HyperScriptBoolean", "HyperScriptNull", "HyperScriptArray", "HyperScriptObject", "HyperScriptNamed",
		"HyperScriptJson", "HyperScriptFieldName", "HyperScriptDuration", "HyperScriptLength", "HyperScriptLambda", "HyperScriptLambdaOfTwo",
	}},
	{"Variables", "Each named for you.", []string{
		"HyperScriptLocalVariable", "HyperScriptElementVariable", "HyperScriptDomVariable", "HyperScriptGlobalVariable",
	}},
	{"Elements", "The element, the event and the rest of the page.", []string{
		"HyperScriptMe", "HyperScriptYou", "HyperScriptIt", "HyperScriptCurrentEvent", "HyperScriptEventTarget", "HyperScriptEventDetail", "HyperScriptBody",
		"HyperScriptWindow", "HyperScriptDocument", "HyperScriptCookies", "HyperScriptClipboard", "HyperScriptSelection",
		"HyperScriptElement", "HyperScriptQuery", "HyperScriptNewClass", "HyperScriptAttribute", "HyperScriptStyle", "HyperScriptComputedStyle",
		"HyperScriptClosest", "HyperScriptNext", "HyperScriptPrevious", "HyperScriptFirst", "HyperScriptLast", "HyperScriptRandom",
	}},
	{"Selectors", "CSS selectors, typed.", []string{
		"HyperScriptTagged", "HyperScriptAnyElement", "HyperScriptSelectorOf", "WithClass", "WithAttribute", "WithAttributeValue", "In", "Not", "Inside", "ChildOf", "Or",
	}},
	{"Operators", "Methods of every value.", []string{
		"Property", "At", "Method", "Plus", "Minus", "Times", "DividedBy", "Modulo", "Equals", "StrictlyEquals", "IsLessThan", "IsGreaterThan", "IsBetween",
		"Matches", "MatchesPattern", "Contains", "IsIn", "StartsWith", "EndsWith", "Precedes", "Follows", "Exists", "IsEmpty", "IgnoringCase", "And", "Or",
		"HyperScriptNot", "HyperScriptNo", "HyperScriptSome", "As", "Asserts", "Where", "SortedBy", "MappedTo", "SplitBy", "JoinedBy", "HyperScriptBeeping",
	}},
	{"Templates and components", "Markup filled in the browser.", []string{
		"HyperScriptNewTemplate", "Parameter", "HyperScriptRender", "HyperScriptPassing", "HyperScriptMarkup", "HyperScriptAround", "HyperScriptTemplateFor",
		"HyperScriptTemplateIf", "HyperScriptTemplateBreak", "HyperScriptTemplateContinue", "HyperScriptInterpolate", "HyperScriptInterpolateUnescaped",
		"HyperScriptNewComponent", "Input", "Given", "Use", "HyperScriptSlot", "HyperScriptNewSlot",
	}},
	{"Definitions", "What belongs to no element.", []string{
		"HyperScriptDefinitions", "HyperScriptNewFunction", "Def", "HyperScriptNewBehavior", "Define", "HyperScriptNewWorker", "HyperScriptNewSocket", "RemoteCall",
		"HyperScriptNewEventSource", "HyperScriptServerEvent", "HyperScriptAddon", "HyperScriptExtensionComponent", "HyperScriptExtensionWorker",
	}},
}

// hyperscriptReference is a card for each group of the hyperscript addon's
// functions and methods.
func hyperscriptReference() IsComponent {
	cards := make([]IsComponent, 0, len(hyperscriptGroups))
	for _, group := range hyperscriptGroups {
		names := Wrap().Gap(2)
		for _, name := range group.names {
			names.Element().Children(Code(Text(name)))
		}
		cards = append(cards, Card(
			CardHeader(CardTitle(Text(group.title)), CardDescription(Text(group.text))),
			CardBody(names),
		).VariantOutline())
	}
	return SimpleGrid(cards...).MinChildWidth(Rem(18)).Gap(4)
}
