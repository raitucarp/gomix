package notification_center

import (
	"strings"
	"testing"
	"time"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
	"github.com/raitucarp/gomix/theme"
)

func assertHas(t *testing.T, html string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(html, want) {
			t.Errorf("lacks %s", want)
		}
	}
}

func inbox() *RootComponent {
	return Root("inbox",
		Item("Build finished", element.Text("All checks passed")).Unread().
			At(time.Date(2027, 1, 2, 9, 30, 0, 0, time.UTC)).Link("/builds/7").MarkReadAt("/notifications/7/read"),
		Item("Comment added"),
	)
}

func TestTheBellOpensTheListWithoutScript(t *testing.T) {
	html := inbox().Element().RenderIn(i18n.English)
	assertHas(t, html,
		`<button`, `popovertarget="inbox"`, `aria-controls="inbox"`, `id="inbox"`, "popover",
		`aria-hidden="true"`, "Notifications", `id="inbox-list"`, `<ul`, `<li`,
		"Build finished", `href="/builds/7"`, `data-unread="true"`, `<time`,
		`action="/notifications/7/read"`, "Mark as read", "No notifications",
		`id="inbox-status"`, `role="status"`, `aria-live="polite"`,
	)
}

func TestUnreadCountIsSeenAndSaid(t *testing.T) {
	html := inbox().Unread(3).Element().RenderIn(i18n.English)
	assertHas(t, html, `id="inbox-count"`, `>3</span>`, "3 unread notifications")
	html = inbox().Unread(0).Element().RenderIn(i18n.English)
	if strings.Contains(html, "unread notification") {
		t.Error("no unread notifications were said")
	}
}

func TestStreamPutsNewNotificationsOnTop(t *testing.T) {
	html := inbox().Stream("/notifications/stream").MarkAllReadAt("/notifications/read").Element().RenderIn(i18n.English)
	assertHas(t, html,
		`sse-connect="/notifications/stream"`, `hx-ext="sse"`, `sse-swap="notification"`, `hx-swap="afterbegin"`,
		`action="/notifications/read"`, "Mark all as read",
	)
}

func TestArrivedCarriesTheItemCountAndAnnouncement(t *testing.T) {
	html := components.Render(Root("inbox").Arrived(Item("Deploy failed").Unread(), 4))
	assertHas(t, html,
		"Deploy failed", `data-unread="true"`,
		`id="inbox-count"`, `hx-swap-oob="innerHTML"`, "4 unread notifications",
		`id="inbox-status"`, "New notification: Deploy failed",
	)
	if strings.Index(html, "Deploy failed") > strings.Index(html, `id="inbox-count"`) {
		t.Error("the item does not come first")
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	css := strings.Join(recipe.CSS(theme.Default), "\n")
	assertHas(t, css, ".gomix-notification-center__count-number", ":has(.gomix-notification-center__item)")
}
