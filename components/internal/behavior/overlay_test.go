package behavior

import (
	"io/fs"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/raitucarp/gomix/element"
)

func TestInvoke(t *testing.T) {
	button := element.Button().Element()
	Invoke(button, "confirm", CommandShowModal)
	assertAttributes(t, button, map[string]string{"commandfor": "confirm", "command": "show-modal"})
}

func TestModal(t *testing.T) {
	dialog := element.Dialog(element.Div().Element()).Element()
	Modal(dialog, ModalOptions{})
	assertAttributes(t, dialog, map[string]string{
		"closedby": "any",
		"x-data":   `gomixModal({"lightDismiss":true,"preventScroll":true})`,
	})

	alert := element.Dialog(element.Div().Element()).Element()
	Modal(alert, ModalOptions{NoLightDismiss: true, AllowScroll: true, DefaultOpen: true})
	assertAttributes(t, alert, map[string]string{
		"closedby": "closerequest",
		"x-data":   `gomixModal({"lightDismiss":false,"preventScroll":false,"open":true})`,
	})
}

func TestInterest(t *testing.T) {
	trigger := element.A().Element()
	Interest(trigger, "profile", InterestOptions{OpenDelay: 600 * time.Millisecond, Native: true})
	assertAttributes(t, trigger, map[string]string{
		"interestfor": "profile",
		"x-data":      `gomixInterest({"target":"profile","openDelay":600,"native":true})`,
	})

	disabled := element.Button().Element()
	Interest(disabled, "hint", InterestOptions{Native: true, Disabled: true})
	if disabled.GetAttribute("interestfor") != "" {
		t.Error("a disabled interest trigger must not point at its popover")
	}
}

// TestOverlayNamesMatchScripts checks that every overlay behaviour has a
// script that defines and registers it, and that the invoker fallback is
// bundled.
func TestOverlayNamesMatchScripts(t *testing.T) {
	for _, name := range overlayDataNames {
		content, err := fs.ReadFile(overlayScripts, "overlay/"+string(name)+".js")
		if err != nil {
			t.Errorf("missing script for %s", name)
			continue
		}
		if !regexp.MustCompile(`\bfunction ` + string(name) + `\(`).Match(content) {
			t.Errorf("%s.js does not define function %s", name, name)
		}
		if !strings.Contains(string(content), `Alpine.data("`+string(name)+`", `+string(name)+`)`) {
			t.Errorf("%s.js does not register %s", name, name)
		}
	}
	script, err := Script()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"gomixModal", "gomixInterest", "commandfor"} {
		if !strings.Contains(script, want) {
			t.Errorf("bundle lacks %s", want)
		}
	}
}

func TestInvokerFallbackRunsEveryCommand(t *testing.T) {
	content, err := fs.ReadFile(overlayScripts, "overlay/gomixInvokers.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range []InvokerCommand{CommandShowModal, CommandClose, CommandRequestClose, CommandTogglePopover, CommandShowPopover, CommandHidePopover} {
		if !strings.Contains(string(content), `"`+string(command)+`": `) {
			t.Errorf("the invoker fallback does not run %s", command)
		}
	}
}

func TestEachPartSkipsNestedInstances(t *testing.T) {
	part := func(scope, name string, children ...element.IsElement) *element.HtmlElement {
		node := element.Div(children...).Element()
		node.AddAttribute("data-scope", scope)
		node.AddAttribute("data-part", name)
		return node
	}
	outer := part("dialog", "root",
		part("dialog", "trigger"),
		part("popover", "trigger"),
		element.Div(part("dialog", "title")),
		part("dialog", "root", part("dialog", "trigger")),
		part("dialog", "trigger"),
	)

	var seen []string
	EachPart(outer, "dialog", func(found WiredPart) {
		seen = append(seen, found.Name+strconv.Itoa(found.Index))
		if found.Name == "trigger" {
			found.Invoke("confirm", CommandShowModal)
		}
	})
	if strings.Join(seen, " ") != "trigger0 title0 trigger1" {
		t.Errorf("visited %v", seen)
	}
	if html := outer.Render(); strings.Count(html, `commandfor="confirm"`) != 2 {
		t.Errorf("triggers of this instance only should be wired:\n%s", html)
	}
}
