package hyperscript

import (
	"net/url"
	"regexp"
	"time"

	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/value"
)

// writtenCase is a piece of hyperscript and what it was written from.
type writtenCase struct {
	name string
	// kind is "expression", "command" or "feature".
	kind    string
	written string
}

// cases writes every command, feature and expression the package offers.
// The test numbers their names in the order they come, as a page does, so
// the expected text is stable.
func cases() []writtenCase {
	button := &fixedComponent{element.Button().Element()}
	panel := &fixedComponent{element.Div().Element()}
	panel.Element().Id("panel")
	open := NewClass()
	count := DomVariable()
	total := GlobalVariable()
	local := LocalVariable()
	mine := ElementVariable()
	changed := NewEvent()
	tasks := GlobalVariable()
	double := NewFunction(1)
	draggable := NewBehavior(1)
	worker := NewWorker()
	address, _ := url.Parse("wss://example.com/live")
	socket := NewSocket(address).Timeout(2 * time.Second).OnJsonMessage(Put(It()).Into(Me()))
	stream, _ := url.Parse("/events")
	priceChanged := ServerEvent("price")
	source := NewEventSource(stream).WithCredentials().OnJson(priceChanged, Log(It()))
	fade := NewViewTransitionType()
	expression := func(name string, written Expression) writtenCase {
		return writtenCase{name: name, kind: "expression", written: written.HyperscriptExpression()}
	}
	command := func(name string, written Command) writtenCase {
		return writtenCase{name: name, kind: "command", written: written.HyperscriptCommand()}
	}
	feature := func(name string, written Feature) writtenCase {
		return writtenCase{name: name, kind: "feature", written: written.HyperscriptFeature()}
	}
	return []writtenCase{
		expression("words", Words(`say "hi" \ ${not} `+"`x`")),
		expression("template", Template(Words("Hello, $"), Me().Property(PropertyFormName), Words("!`"))),
		expression("number", Number(2.5)),
		expression("boolean", Boolean(true)),
		expression("null", Null()),
		expression("array", Array(Number(1), Words("two"))),
		expression("object", Object(Named(PropertyFormName, Words("Ada")), Named(PropertyValue, Number(3)))),
		expression("duration seconds", Duration(2*time.Second)),
		expression("duration milliseconds", Duration(250*time.Millisecond)),
		expression("length", Length(value.Px(12))),
		expression("lambda", Array(Number(1)).Method(MethodMap, Lambda(func(item Value) Expression { return item.Times(Number(2)) }))),
		expression("lambda of two", LambdaOfTwo(func(first, second Value) Expression { return first.Plus(second) })),
		expression("magic", Array(Me(), Body(), Window(), Document(), It(), CurrentEvent(), EventTarget(), EventDetail())),
		expression("storage", Array(LocalStorage().Method(MethodGetItem, Words("theme")), SessionStorage().Method(MethodSetItem, Words("tab"), Words("open")), CurrentEvent().Property(PropertyNewValue))),
		expression("variables", Array(local, mine, count, total)),
		expression("element", Element(panel)),
		expression("generated id", Element(button)),
		expression("class", open),
		expression("query", Query(Tagged(TagButton).WithClass(open).In(PseudoFocus).Inside(Tagged(TagNavigation)))),
		expression("query child", Query(Tagged(TagListItem).ChildOf(Tagged(TagUnorderedList)).Not(AnyElement().WithAttribute(AttributeHidden)))),
		expression("query attribute value", Query(Tagged(TagInput).WithAttributeValue(AttributeType, "checkbox"))),
		expression("attribute", Attribute(AttributeAriaExpanded)),
		expression("attribute of", Attribute(AttributeTitle).Of(Element(panel))),
		expression("style", Style(StyleOpacity)),
		expression("style of", Style(StyleColor).Of(Element(panel))),
		expression("computed style", ComputedStyle(StyleWidth)),
		expression("closest", Closest(Tagged(TagForm))),
		expression("closest parent", Closest(Tagged(TagDiv)).Parent()),
		expression("closest to", Closest(Tagged(TagSection)).To(Element(panel))),
		expression("next", Next(Tagged(TagButton)).Within(Element(panel)).Wrapping()),
		expression("previous", Previous(Tagged(TagButton)).From(Element(panel))),
		expression("first last random", Array(First(Query(Tagged(TagListItem))), Last(tasks), Random(tasks))),
		expression("property", Me().Property(PropertyValue)),
		expression("at", tasks.At(Number(0)).Property(PropertyFormName)),
		expression("method", Me().Method(MethodQuerySelector, Words("input"))),
		expression("math", Number(1).Plus(Number(2)).Times(Number(3)).Minus(Number(1)).DividedBy(Number(2)).Modulo(Number(5))),
		expression("comparison", count.Equals(Number(1)).Or(count.NotEquals(Number(2))).And(count.IsAtLeast(Number(0)))),
		expression("strict", count.StrictlyEquals(Number(1)).And(count.StrictlyNotEquals(Null()))),
		expression("ordering", count.IsLessThan(Number(1)).Or(count.IsAtMost(Number(2))).Or(count.IsGreaterThan(Number(3)))),
		expression("matches", Me().Matches(Tagged(TagButton).In(PseudoDisabled)).Or(Me().DoesNotMatch(AnyElement().WithClass(open)))),
		expression("pattern", Words("abc").MatchesPattern(regexp.MustCompile(`^a\w+$`))),
		expression("contains", tasks.Contains(Number(1)).Or(tasks.DoesNotContain(Number(2)))),
		expression("in", Number(1).IsIn(tasks).Or(Number(2).IsNotIn(tasks))),
		expression("found in", Query(Tagged(TagParagraph)).In(Element(panel))),
		expression("text tests", Words("abc").StartsWith(Words("a")).And(Words("abc").EndsWith(Words("C")).IgnoringCase())),
		expression("between", count.IsBetween(Number(1), Number(10))),
		expression("order of elements", Me().Precedes(Element(panel)).Or(Me().Follows(Element(panel)))),
		expression("presence", Me().Exists().And(tasks.IsEmpty().Or(tasks.IsNotEmpty()))),
		expression("not no some", Not(count).Or(No(tasks)).Or(Some(tasks))),
		expression("as", Words("5").As(ConversionInt).As(ConversionString)),
		expression("fixed", Number(3.14159).As(ConversionFixed(2))),
		expression("asserts", count.Asserts(TypeNumber).Plus(total.AssertsPresent(TypeNumber))),
		expression("where", tasks.Where(It().Property(PropertyChecked)).SortedBy(It().Property(PropertyFormName)).Descending()),
		expression("mapped", tasks.MappedTo(It().Property(PropertyFormName)).JoinedBy(Words(", "))),
		expression("split", Words("a,b").SplitBy(Words(","))),
		expression("beeping", Beeping(count)),
		expression("function call", double.Call(Number(2))),
		expression("worker call", worker.Call(double, Number(2))),
		expression("socket call", socket.RemoteCall(MethodName("increment"), Number(41))),
		expression("component input", NewComponent().Input()),
		expression("field name", Me().Property(FieldName(func(stall *testStall) any { return &stall.Open }))),
		expression("json", Json([]testStall{{Name: "Bakery & co", Open: true, Hours: 8}})),
		expression("console", Console().Method(MethodWarn, Words("careful"))),
		command("add classes", Add(open, NewClass()).To(Element(panel)).When(It().Matches(AnyElement()))),
		command("add attribute", Add(Attribute(AttributeDisabled))),
		command("add attribute value", Add(Attribute(AttributeAriaBusy).Equal("true")).To(Me())),
		command("add styles", Add(Styles(Styled(StyleColor, Words("red")), Styled(StyleFontSize, Length(value.Rem(2)))))),
		command("remove styles", Remove(StyleNames(StyleColor, StyleFontSize))),
		command("remove", Remove(open).From(Query(Tagged(TagButton))).When(It().IsNotIn(Array(Me())))),
		command("remove element", Remove(Element(panel))),
		command("append", Append(Words("!")).To(Me())),
		command("toggle", Toggle(open).On(Element(panel)).For(Duration(time.Second))),
		command("toggle until", Toggle(Attribute(AttributeDisabled)).Until(Listen(EventMouseUp).From(Body()))),
		command("toggle between", ToggleBetween(open, NewClass())),
		command("toggle style", ToggleStyle(StyleDisplay).Of(Element(panel))),
		command("toggle style between", ToggleStyle(StyleOpacity).Between(Number(0), Number(0.5), Number(1))),
		command("toggle value", ToggleValue(total, Words("edit"), Words("preview"))),
		command("take", Take(open).From(Query(Tagged(TagButton))).For(Me())),
		command("take attribute", TakeAttribute(AttributeAriaSelected).Valued("true").From(Query(Tagged(TagButton))).Leaving(Words("false")).For(Me())),
		command("take leaving class", Take(open).Leaving(NewClass()).From(Query(Tagged(TagButton)))),
		command("put into", Put(Words("hi")).Into(Element(panel))),
		command("put before", Put(Words("<b>a</b>")).Before(Me())),
		command("put after", Put(Words("z")).After(Me())),
		command("put at start", Put(Words("a")).AtStartOf(Me())),
		command("put at end", Put(Words("b")).AtEndOf(Me())),
		command("set", Set(count, Number(1))),
		command("set property", Set(Me().Property(PropertyTextContent), Words("x"))),
		command("set attribute", Set(Attribute(AttributeAriaExpanded).Of(Element(panel)), Boolean(true))),
		command("set style", Set(Style(StyleBackgroundColor), Words("teal"))),
		command("set on", SetOn(Me(), Named(PropertyTextContent, Words("x")), Named(PropertyTitle, Words("y")))),
		command("default", Default(total, Number(0))),
		command("swap", Swap(count, total)),
		command("increment", Increment(count).By(Number(2))),
		command("decrement", Decrement(Attribute(AttributeValue))),
		command("if", If(count.IsGreaterThan(Number(2)), Log(Words("many"))).ElseIf(count.Equals(Number(1)), Log(Words("one"))).Else(Log(Words("none")))),
		command("for each", ForEach(tasks, func(item, index Value) []Command {
			return []Command{Put(item.Property(PropertyFormName)).AtEndOf(Me()), If(index.IsGreaterThan(Number(3)), Break())}
		}).Else(Put(Words("empty")).Into(Me()))),
		command("repeat each", RepeatEach(tasks, Log(It()), Continue())),
		command("repeat while", RepeatWhile(count.IsLessThan(Number(3)), Increment(count))),
		command("repeat until", RepeatUntil(count.IsAtLeast(Number(3)), Increment(count))),
		command("repeat until event", RepeatUntilEvent(Listen(EventClick).From(Element(panel)), Wait(time.Second))),
		command("repeat times", RepeatTimes(Number(3), Increment(count))),
		command("repeat forever", RepeatForever(Wait(time.Second), If(count.IsGreaterThan(Number(3)), Exit()))),
		command("repeat then while", RepeatThenWhile(count.IsLessThan(Number(3)), Increment(count))),
		command("repeat then until", RepeatThenUntil(count.IsAtLeast(Number(3)), Increment(count))),
		command("return", Return(count)),
		command("throw", Throw(Words("broken"))),
		command("halt", Halt()),
		command("halt bubbling", HaltBubbling()),
		command("halt default", HaltDefault()),
		command("halt event", HaltEvent()),
		command("halt event bubbling", HaltEventBubbling()),
		command("halt event default", HaltEventDefault()),
		command("breakpoint", Breakpoint()),
		command("wait", Wait(1500*time.Millisecond)),
		command("wait for", WaitFor(Listen(EventTransitionEnd), Listen(changed).From(Body())).OrTimeout(2*time.Second)),
		command("wait taking", WaitFor(Listen(EventMouseMove).Taking(PropertyClientX))),
		command("settle", Settle(Me())),
		command("call", Call(Me().Method(MethodFocus))),
		command("get", Get(count.Plus(Number(1)))),
		command("log", Log(count, total).With(Console().Property(PropertyName(MethodError)))),
		command("beep", Beep(count)),
		command("send", Send(changed).Detail(Named(PropertyValue, Number(1))).To(Element(panel))),
		command("send event", Send(EventFocus)),
		command("fetch", Fetch(Words("/api/tasks")).As(FetchJson).Options(Named(FetchMethod, Words("POST")), Named(FetchBody, Words("{}"))).DoNotThrow()),
		command("fetch template", Fetch(Template(Words("/api/"), count)).Converted(ConversionHtml)),
		command("go to", GoTo(Words("/about")).InNewWindow()),
		command("go back", GoBack()),
		command("scroll to", ScrollTo(Element(panel)).At(ScrollTop, ScrollCenter).Offset(-20).In(Body()).Smoothly()),
		command("scroll to plain", ScrollTo(Me())),
		command("scroll by", ScrollBy(ScrollDown, 100).Of(Element(panel)).Instantly()),
		command("show", Show(Element(panel)).Displaying(DisplayFlex).When(count.IsGreaterThan(Number(0)))),
		command("hide", Hide(Me()).With(VisibilityOpacity)),
		command("make", Make(ClassUrl).From(Words("/a"), Words("https://example.com")).Called(local)),
		command("make element", MakeElement(Tagged(TagParagraph).WithClass(open))),
		command("measure", Measure(Me())),
		command("measure keeping", Measure(Me()).Keeping(MeasureWidth, MeasureHeight)),
		command("measure other", Measure(Element(panel)).Keeping(MeasureTop)),
		command("morph", Morph(Element(panel), Words("<div id='panel'>new</div>"))),
		command("pick first", PickFirst(Number(2), tasks)),
		command("pick last", PickLast(Number(2), tasks)),
		command("pick random", PickRandom(tasks)),
		command("pick random count", PickRandomCount(Number(2), tasks)),
		command("pick item", PickItem(Number(1), tasks)),
		command("pick items", PickItems(Number(1), RangeEnd(), tasks).Inclusive()),
		command("pick characters", PickCharacters(RangeStart(), Number(3), Words("hello")).Exclusive()),
		command("pick match", PickMatch(regexp.MustCompile(`(\w+) (\w+)`), Words("hello world"))),
		command("pick matches", PickMatches(regexp.MustCompile(`\d`), Words("a1b2"))),
		command("tell", Tell(Query(Tagged(TagButton)), Add(open).To(You()))),
		command("transition", Transition(Towards(StyleOpacity, Number(0)).From(Number(1)), Towards(StyleWidth, Length(value.Px(10)))).Over(300*time.Millisecond)),
		command("transition of", Transition(Towards(StyleOpacity, Number(1))).Of(Element(panel)).Using(Words("all 1s ease-in"))),
		command("view transition", StartViewTransition(Put(Words("next")).Into(Me())).Using(fade)),
		command("empty", Empty(Element(panel))),
		command("focus blur", Focus(Me())),
		command("blur", Blur(Me())),
		command("select", SelectText(Me())),
		command("reset", Reset(Closest(Tagged(TagForm)))),
		command("open", Open(Element(panel))),
		command("close", Close(Element(panel))),
		command("open fullscreen", OpenFullscreen(Me())),
		command("close fullscreen", CloseFullscreen()),
		command("ask", Ask(Words("Name?"))),
		command("answer", Answer(Words("Saved"))),
		command("answer choosing", AnswerChoosing(Words("Delete?"), Words("yes"), Words("no"))),
		command("speak", Speak(Words("Hello")).Rate(1.2).Pitch(1).Volume(0.5)),
		command("javascript", JavaScriptCommand("return 1 + 1")),
		command("render", Render(NewTemplate(), Named(PropertyFormName, Words("Ada")))),
		feature("on", On(EventClick, Add(open))),
		feature("on options", On(Listen(EventClick).Every().Filter(Argument(PropertyCtrlKey)).Taking(PropertyCtrlKey).CountBetween(2, 4).From(Element(panel)).Debounced(300*time.Millisecond), Log(It()))),
		feature("on once", On(Listen(EventClick).Once().Within(Query(Tagged(TagListItem))), Log(It()))),
		feature("on elsewhere", On(Listen(EventClick).Elsewhere().CountFrom(2).Throttled(time.Second), Remove(open))),
		feature("on or queue", On(Listen(EventKeyDown).Count(1).Or(Listen(changed)).Queue(QueueAll), Log(It()))),
		feature("on catch", On(EventClick, Call(double.Call(Number(1)))).Catch(func(thrown Value) []Command { return []Command{Log(thrown)} }).Finally(Log(Words("done")))),
		feature("on mutation", On(Mutation().OfAttributes(AttributeTitle, AttributeHidden), Put(Words("changed")).Into(Me()))),
		feature("on mutation kinds", On(Mutation().Of(MutationChildren, MutationEverythingIn), Log(It()))),
		feature("on intersection", On(Listen(Intersection().Threshold(0.5).Margin(value.Px(10))).Taking(PropertyIntersecting), If(Argument(PropertyIntersecting), Add(open)))),
		feature("on resize", On(Listen(EventResize).Taking(PropertyWidth, PropertyHeight), Put(Template(Argument(PropertyWidth), Words("x"), Argument(PropertyHeight))).Into(Me()))),
		feature("on lifecycle", On(EventFetchError, Log(EventDetail()))),
		feature("init", Init(Set(count, Number(0)))),
		feature("init immediately", InitImmediately(Log(Words("now")))),
		feature("live", Live(Set(Me().Property(PropertyTextContent), count))),
		feature("when", When(count.Or(total), Log(It()))),
		feature("bind", Bind(count, Me())),
		feature("bind control", BindControl(Me(), count)),
		feature("declare", Declare(mine, Number(0))),
		feature("javascript", JavaScript("return { ready: true }")),
		feature("def", double.Def(Return(double.Parameter(0).Times(Number(2)))).Catch(func(thrown Value) []Command { return []Command{Log(thrown)} }).Finally(Log(Words("done")))),
		feature("behavior", draggable.Define(On(EventClick, Log(draggable.Parameter(0))))),
		feature("install", draggable.Install(Words("handle"))),
		feature("worker", worker.Define([]string{"/scripts/heavy.js"}, double.Def(Return(double.Parameter(0))))),
		feature("socket", socket),
		feature("event source", source),
	}
}

// testStall is a Go value written as JSON.
type testStall struct {
	Name  string `json:"name"`
	Open  bool   `json:"open,omitempty"`
	Hours int
}

// fixedComponent is an element as a component, for the cases.
type fixedComponent struct {
	element *element.HtmlElement
}

func (component *fixedComponent) Element() *element.HtmlElement { return component.element }

func (component *fixedComponent) Render() string { return component.element.Render() }
