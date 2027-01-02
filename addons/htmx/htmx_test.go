package htmx

import (
	"testing"
	"time"

	"github.com/raitucarp/gomix"
	"github.com/raitucarp/gomix/element"
)

// button returns a fresh element to write attributes on.
func button() *element.HtmlElement {
	return element.Button(element.Text("Go")).Element()
}

func TestAttributes(t *testing.T) {
	cases := []struct {
		name      string
		build     func(*htmx)
		attribute string
		want      string
	}{
		{"get", func(builder *htmx) { builder.Get("/a") }, "hx-get", "/a"},
		{"post", func(builder *htmx) { builder.Post("/a") }, "hx-post", "/a"},
		{"put", func(builder *htmx) { builder.Put("/a") }, "hx-put", "/a"},
		{"patch", func(builder *htmx) { builder.Patch("/a") }, "hx-patch", "/a"},
		{"delete", func(builder *htmx) { builder.Delete("/a") }, "hx-delete", "/a"},
		{"target css", func(builder *htmx) { builder.Target("#result") }, "hx-target", "#result"},
		{"target this", func(builder *htmx) { builder.TargetThis() }, "hx-target", "this"},
		{"target closest", func(builder *htmx) { builder.Target(Closest("tr")) }, "hx-target", "closest tr"},
		{"target find", func(builder *htmx) { builder.Target(Find(".body")) }, "hx-target", "find .body"},
		{"target next matching", func(builder *htmx) { builder.Target(NextMatching("p")) }, "hx-target", "next p"},
		{"target previous matching", func(builder *htmx) { builder.Target(PreviousMatching("p")) }, "hx-target", "previous p"},
		{"select", func(builder *htmx) { builder.Select("#list") }, "hx-select", "#list"},
		{"select out of band", func(builder *htmx) { builder.SelectOutOfBand("#alert", "#count:afterbegin") }, "hx-select-oob", "#alert,#count:afterbegin"},
		{"swap out of band", func(builder *htmx) { builder.SwapOutOfBand() }, "hx-swap-oob", "true"},
		{"swap", func(builder *htmx) { builder.SwapOuterHTML() }, "hx-swap", "outerHTML"},
		{"swap modifiers", func(builder *htmx) {
			builder.SwapBeforeEnd().Transition().SwapDelay(500*time.Millisecond).SettleDelay(time.Second).IgnoreTitle().ScrollBottom().ShowOf("window", Top).NoFocusScroll()
		}, "hx-swap", "beforeend transition:true swap:500ms settle:1s ignoreTitle:true scroll:bottom show:top showTarget:window focusScroll:false"},
		{"show none", func(builder *htmx) { builder.ShowNone() }, "hx-swap", "show:none"},
		{"scroll of", func(builder *htmx) { builder.ScrollOf("#log", Bottom) }, "hx-swap", "scroll:bottom scrollTarget:#log"},
		{"scroll of a relative selector", func(builder *htmx) { builder.SwapInnerHTML().ScrollOf(Closest("ul"), Top) }, "hx-swap", "innerHTML scroll:top scrollTarget:'closest ul'"},
		{"scroll after scroll of", func(builder *htmx) { builder.ScrollOf("#log", Bottom).ScrollTop() }, "hx-swap", "scroll:top"},
		{"trigger", func(builder *htmx) { builder.TriggerRevealed() }, "hx-trigger", "revealed"},
		{"triggers add up", func(builder *htmx) {
			builder.TriggerLoad().TriggerWith(Every(2 * time.Second))
		}, "hx-trigger", "load, every 2s"},
		{"trigger modifiers", func(builder *htmx) {
			builder.TriggerWith(On(KeyUp).Filter("key=='Enter'").Changed().Delay(300*time.Millisecond), On(Click).Once().FromWindow())
		}, "hx-trigger", "keyup[key=='Enter'] changed delay:300ms, click once from:window"},
		{"trigger intersect", func(builder *htmx) {
			builder.TriggerWith(On(Intersect).Root("#scroller").Threshold(0.5).Throttle(time.Second).Consume().EventTarget("li").From(Closest("ul")))
		}, "hx-trigger", "intersect root:#scroller threshold:0.5 throttle:1s consume target:li from:'closest ul'"},
		{"trigger target with a space", func(builder *htmx) { builder.TriggerWith(On(Click).EventTarget("li a")) }, "hx-trigger", "click target:'li a'"},
		{"vals", func(builder *htmx) { builder.Vals(map[string]any{"b": 2, "a": "one"}) }, "hx-vals", `{"a":"one","b":2}`},
		{"headers", func(builder *htmx) { builder.Headers(map[string]string{"X-Token": "t"}) }, "hx-headers", `{"X-Token":"t"}`},
		{"include", func(builder *htmx) { builder.Include(Closest("form")) }, "hx-include", "closest form"},
		{"encoding", func(builder *htmx) { builder.MultipartEncoding() }, "hx-encoding", "multipart/form-data"},
		{"boost", func(builder *htmx) { builder.Boost() }, "hx-boost", "true"},
		{"no boost", func(builder *htmx) { builder.NoBoost() }, "hx-boost", "false"},
		{"push url", func(builder *htmx) { builder.PushURL() }, "hx-push-url", "true"},
		{"push url to", func(builder *htmx) { builder.PushURLTo("/b") }, "hx-push-url", "/b"},
		{"no push url", func(builder *htmx) { builder.NoPushURL() }, "hx-push-url", "false"},
		{"replace url", func(builder *htmx) { builder.ReplaceURL() }, "hx-replace-url", "true"},
		{"replace url to", func(builder *htmx) { builder.ReplaceURLTo("/b") }, "hx-replace-url", "/b"},
		{"no replace url", func(builder *htmx) { builder.NoReplaceURL() }, "hx-replace-url", "false"},
		{"indicator", func(builder *htmx) { builder.Indicator("#spinner") }, "hx-indicator", "#spinner"},
		{"disable", func(builder *htmx) { builder.DisableThis() }, "hx-disable", "this"},
		{"confirm", func(builder *htmx) { builder.Confirm("Sure?") }, "hx-confirm", "Sure?"},
		{"prompt", func(builder *htmx) { builder.Prompt("Name?") }, "hx-prompt", "Name?"},
		{"validate", func(builder *htmx) { builder.Validate() }, "hx-validate", "true"},
		{"sync default", func(builder *htmx) { builder.SyncAbort() }, "hx-sync", "this:abort"},
		{"sync with", func(builder *htmx) { builder.SyncQueueLast().SyncWith(Closest("form")) }, "hx-sync", "closest form:queue last"},
		{"connect socket", func(builder *htmx) { builder.ConnectSocket("/ws/rooms/1") }, "hx-ws:connect", "/ws/rooms/1"},
		{"connect event stream", func(builder *htmx) { builder.ConnectEventStream("/events/1") }, "hx-sse:connect", "/events/1"},
		{"close on server event", func(builder *htmx) { builder.ConnectEventStream("/events/1", "done") }, "hx-sse:close", "done"},
		{"swap on server event", func(builder *htmx) { builder.SwapOnServerEvent(gomix.ServerMessage, "price") }, "data-sse-swap", "message,price"},
		{"trigger on server event", func(builder *htmx) { builder.TriggerWith(ServerEventOf("price")) }, "hx-trigger", `price from:'closest [hx-sse\:connect]'`},
		{"trigger on unnamed server message", func(builder *htmx) { builder.TriggerWith(ServerEventOf(gomix.ServerMessage)) }, "hx-trigger", `sse:message from:'closest [hx-sse\:connect]'`},
		{"swap out of band with", func(builder *htmx) { builder.SwapOutOfBand(SwapBeforeEnd) }, "hx-swap-oob", "beforeend"},
		{"swap out of band into", func(builder *htmx) { builder.SwapOutOfBandInto(SwapAfterBegin, "#messages") }, "hx-swap-oob", "afterbegin:#messages"},
		{"inherited", func(builder *htmx) { builder.Inherited().Target(Closest("li")) }, "hx-target:inherited", "closest li"},
		{"inherited swap adds up", func(builder *htmx) { builder.SwapOuterHTML().Inherited().Transition() }, "hx-swap:inherited", "outerHTML transition:true"},
		{"inherited boost", func(builder *htmx) { builder.Inherited().Boost() }, "hx-boost:inherited", "true"},
		{"inherited leaves requests alone", func(builder *htmx) { builder.Inherited().Get("/a") }, "hx-get", "/a"},
		{"request", func(builder *htmx) {
			builder.RequestTimeout(2 * time.Second).RequestWithCredentials()
		}, "hx-config", `{"timeout":2000,"credentials":"include"}`},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			builder := Htmx(button())
			test.build(builder)
			if got := builder.Element().GetAttribute(test.attribute); got != test.want {
				t.Errorf("%s = %q, want %q", test.attribute, got, test.want)
			}
		})
	}
}

func TestBooleanAttributes(t *testing.T) {
	builder := Htmx(button()).Ignore().Preserve().HistoryElement().SendToSocket()
	rendered := builder.Render()
	for _, attribute := range []string{"hx-ignore", "hx-preserve", "hx-history-elt", "hx-ws:send"} {
		if !containsWord(rendered, attribute) {
			t.Errorf("%s missing from %s", attribute, rendered)
		}
	}
}

func TestInheritedReplacesTheAttributeItWrote(t *testing.T) {
	builder := Htmx(button()).SwapInnerHTML().Inherited().IgnoreTitle()
	rendered := builder.Render()
	if containsWord(rendered, "hx-swap") || !containsWord(rendered, "hx-swap:inherited") {
		t.Errorf("want hx-swap written once, inherited: %s", rendered)
	}
}

func TestValsThatAreNotJSON(t *testing.T) {
	builder := Htmx(button()).Vals(map[string]any{"channel": make(chan int)})
	if got := builder.Element().GetAttribute("hx-vals"); got != "" {
		t.Errorf("hx-vals = %q, want it left out", got)
	}
}

func TestFormatDuration(t *testing.T) {
	cases := map[time.Duration]string{
		time.Second:             "1s",
		90 * time.Second:        "90s",
		1500 * time.Millisecond: "1500ms",
		250 * time.Millisecond:  "250ms",
	}
	for duration, want := range cases {
		if got := formatDuration(duration); got != want {
			t.Errorf("formatDuration(%v) = %q, want %q", duration, got, want)
		}
	}
}
