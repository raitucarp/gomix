package component

import "time"

func init() {
	Register(ComponentPage{
		Name:        "NotificationCenter",
		Summary:     "A bell that shows how many notifications are unread and opens their list, which grows as new ones arrive from the server.",
		AlsoKnownAs: []string{"Notification inbox", "Notification bell", "Activity feed"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicNotificationCenter),
			Demonstrate("Marking notifications as read", readNotificationCenter),
			Demonstrate("Nothing to show", emptyNotificationCenter),
		},
		Parts: []AnatomyPart{
			Anatomy("NotificationCenter", "div", "Holds the popover and a live region outside it that says each new notification."),
			Anatomy("trigger", "button", "The bell, its name and the unread count; it opens the list."),
			Anatomy("list", "ul", "The notifications, newest first, in a native popover."),
			Anatomy("NotificationCenterItem", "li", "One notification: its title, what is below it and when it came; Link makes it a link."),
			Anatomy("mark as read", "form", "A form that posts to the server to mark one notification, or all of them, as read."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Enter, Space", "Opens or closes the list from the bell."),
			Keystroke("Escape", "Closes the list and returns focus to the bell."),
			Keystroke("Tab", "Moves through the notifications' links and buttons."),
		},
		Accessibility: []string{
			"The list is a native popover opened by the bell, so it opens, closes on Escape and returns focus with no script.",
			"The bell's name says how many notifications are unread, not only the number drawn on it.",
			"With Stream, htmx keeps the page connected to a server-sent event stream: each NotificationEvent puts a new item at the top of the list and updates the count.",
			"A new notification's title is said in a live region outside the popover, so it is heard while the list is closed.",
		},
	})
}

// notificationsSeen is the moment the notification examples are dated from.
var notificationsSeen = time.Date(2027, time.January, 4, 9, 30, 0, 0, time.UTC)

func basicNotificationCenter() IsComponent {
	return NotificationCenter("inbox",
		NotificationCenterItem("Build 7 finished").Unread().At(notificationsSeen).Link("/builds/7"),
		NotificationCenterItem("Grace Hopper commented on your post", Text("Nice work on the charts.")).Unread().At(notificationsSeen.Add(-20*time.Minute)),
		NotificationCenterItem("Invoice 1042 was paid").At(notificationsSeen.Add(-3*time.Hour)),
	).Unread(2)
}

func readNotificationCenter() IsComponent {
	return NotificationCenter("alerts",
		NotificationCenterItem("Disk space is low on server 3").Unread().At(notificationsSeen).
			MarkReadAt("/notifications/31/read"),
		NotificationCenterItem("Backup completed").At(notificationsSeen.Add(-6*time.Hour)),
	).Unread(1).MarkAllReadAt("/notifications/read")
}

func emptyNotificationCenter() IsComponent {
	return NotificationCenter("mentions").Unread(0)
}
