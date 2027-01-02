// Package notification_center renders a notification centre: a bell that
// shows how many notifications are unread and opens their list, which
// grows as new ones arrive over a server-sent event stream.
//
// The list is a native popover opened by the bell, so it opens, closes on
// Escape and returns focus with no script. With Stream, htmx keeps the
// page connected: each NotificationEvent the stream sends puts a new item
// at the top of the list, updates the count and says the notification's
// title in a live region outside the popover, so it is heard while the
// list is closed. Forms mark one notification or all of them as read.
//
//	inbox := notification_center.Root("inbox",
//		notification_center.Item("Build finished").Unread().At(finished).Link("/builds/7"),
//	).Unread(1).Stream("/notifications/stream").MarkAllReadAt("/notifications/read")
//
// The stream sends Arrived, whose item goes to the top of the list:
//
//	stream.SendEvent(notification_center.NotificationEvent,
//		notification_center.Root("inbox").Arrived(item, unread))
package notification_center

//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
