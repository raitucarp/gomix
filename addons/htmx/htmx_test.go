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
		}, "hx-swap", "beforeend transition:true swap:500ms settle:1s ignoreTitle:true scroll:bottom show:window:top focus-scroll:false"},
		{"show none", func(builder *htmx) { builder.ShowNone() }, "hx-swap", "show:none"},
		{"scroll of", func(builder *htmx) { builder.ScrollOf("#log", Bottom) }, "hx-swap", "scroll:#log:bottom"},
		{"trigger", func(builder *htmx) { builder.TriggerRevealed() }, "hx-trigger", "revealed"},
		{"triggers add up", func(builder *htmx) {
			builder.TriggerLoad().TriggerWith(Every(2 * time.Second))
		}, "hx-trigger", "load, every 2s"},
		{"trigger modifiers", func(builder *htmx) {
			builder.TriggerWith(On(KeyUp).Filter("key=='Enter'").Changed().Delay(300*time.Millisecond).QueueLast(), On(Click).Once().FromWindow())
		}, "hx-trigger", "keyup[key=='Enter'] changed delay:300ms queue:last, click once from:window"},
		{"trigger intersect", func(builder *htmx) {
			builder.TriggerWith(On(Intersect).Root("#scroller").Threshold(0.5).Throttle(time.Second).Consume().EventTarget("li").From(Closest("ul")))
		}, "hx-trigger", "intersect root:#scroller threshold:0.5 throttle:1s consume target:li from:closest ul"},
		{"vals", func(builder *htmx) { builder.Vals(map[string]any{"b": 2, "a": "one"}) }, "hx-vals", `{"a":"one","b":2}`},
		{"headers", func(builder *htmx) { builder.Headers(map[string]string{"X-Token": "t"}) }, "hx-headers", `{"X-Token":"t"}`},
		{"include", func(builder *htmx) { builder.Include(Closest("form")) }, "hx-include", "closest form"},
		{"params all", func(builder *htmx) { builder.ParamsAll() }, "hx-params", "*"},
		{"params none", func(builder *htmx) { builder.ParamsNone() }, "hx-params", "none"},
		{"params only", func(builder *htmx) { builder.ParamsOnly("a", "b") }, "hx-params", "a,b"},
		{"params except", func(builder *htmx) { builder.ParamsExcept("a", "b") }, "hx-params", "not a,b"},
		{"encoding", func(builder *htmx) { builder.MultipartEncoding() }, "hx-encoding", "multipart/form-data"},
		{"boost", func(builder *htmx) { builder.Boost() }, "hx-boost", "true"},
		{"no boost", func(builder *htmx) { builder.NoBoost() }, "hx-boost", "false"},
		{"push url", func(builder *htmx) { builder.PushURL() }, "hx-push-url", "true"},
		{"push url to", func(builder *htmx) { builder.PushURLTo("/b") }, "hx-push-url", "/b"},
		{"no push url", func(builder *htmx) { builder.NoPushURL() }, "hx-push-url", "false"},
		{"replace url", func(builder *htmx) { builder.ReplaceURL() }, "hx-replace-url", "true"},
		{"replace url to", func(builder *htmx) { builder.ReplaceURLTo("/b") }, "hx-replace-url", "/b"},
		{"no replace url", func(builder *htmx) { builder.NoReplaceURL() }, "hx-replace-url", "false"},
		{"no history", func(builder *htmx) { builder.NoHistory() }, "hx-history", "false"},
		{"indicator", func(builder *htmx) { builder.Indicator("#spinner") }, "hx-indicator", "#spinner"},
		{"disabled element", func(builder *htmx) { builder.DisabledElementThis() }, "hx-disabled-elt", "this"},
		{"confirm", func(builder *htmx) { builder.Confirm("Sure?") }, "hx-confirm", "Sure?"},
		{"prompt", func(builder *htmx) { builder.Prompt("Name?") }, "hx-prompt", "Name?"},
		{"validate", func(builder *htmx) { builder.Validate() }, "hx-validate", "true"},
		{"sync default", func(builder *htmx) { builder.SyncAbort() }, "hx-sync", "this:abort"},
		{"sync with", func(builder *htmx) { builder.SyncQueueLast().SyncWith(Closest("form")) }, "hx-sync", "closest form:queue last"},
		{"extensions", func(builder *htmx) { builder.Extensions("json-enc", "preload") }, "hx-ext", "json-enc,preload"},
		{"extensions add up", func(builder *htmx) {
			builder.Extensions("preload").ConnectSocket("/ws").Extensions(ExtensionWebSocket)
		}, "hx-ext", "preload,ws"},
		{"connect socket", func(builder *htmx) { builder.ConnectSocket("/ws/rooms/1") }, "ws-connect", "/ws/rooms/1"},
		{"connect event stream", func(builder *htmx) { builder.ConnectEventStream("/events/1") }, "sse-connect", "/events/1"},
		{"connect event stream turns it on", func(builder *htmx) { builder.ConnectEventStream("/events/1") }, "hx-ext", "sse"},
		{"close on server event", func(builder *htmx) { builder.ConnectEventStream("/events/1", "done") }, "sse-close", "done"},
		{"swap on server event", func(builder *htmx) { builder.SwapOnServerEvent(gomix.ServerMessage, "price") }, "sse-swap", "message,price"},
		{"trigger on server event", func(builder *htmx) { builder.Trigger(ServerEventOf("price")) }, "hx-trigger", "sse:price"},
		{"swap out of band with", func(builder *htmx) { builder.SwapOutOfBand(SwapBeforeEnd) }, "hx-swap-oob", "beforeend"},
		{"swap out of band into", func(builder *htmx) { builder.SwapOutOfBandInto(SwapAfterBegin, "#messages") }, "hx-swap-oob", "afterbegin:#messages"},
		{"inherit", func(builder *htmx) { builder.Inherit("hx-target", "hx-swap") }, "hx-inherit", "hx-target hx-swap"},
		{"inherit all", func(builder *htmx) { builder.InheritAll() }, "hx-inherit", "*"},
		{"disinherit", func(builder *htmx) { builder.Disinherit("hx-target") }, "hx-disinherit", "hx-target"},
		{"disinherit all", func(builder *htmx) { builder.DisinheritAll() }, "hx-disinherit", "*"},
		{"request", func(builder *htmx) {
			builder.RequestTimeout(2 * time.Second).RequestWithCredentials().RequestWithoutHeaders()
		}, "hx-request", `{"timeout":2000,"credentials":true,"noHeaders":true}`},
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
	builder := Htmx(button()).Disable().Preserve().HistoryElement().SendToSocket()
	rendered := builder.Render()
	for _, attribute := range []string{"hx-disable", "hx-preserve", "hx-history-elt", "ws-send"} {
		if !containsWord(rendered, attribute) {
			t.Errorf("%s missing from %s", attribute, rendered)
		}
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
