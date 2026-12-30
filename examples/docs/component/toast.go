package component

import "time"

func init() {
	Register(ComponentPage{
		Name:        "Toast",
		Summary:     "A brief message in a corner of the page that leaves on its own.",
		AlsoKnownAs: []string{"Snackbar", "Notification", "Toaster"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicToast),
			Demonstrate("Types", toastTypes),
			Demonstrate("With an action", toastWithAction),
			Demonstrate("Persistent and closable", persistentToast),
			Demonstrate("A toast in the page", renderedToast),
		},
		Parts: []AnatomyPart{
			Anatomy("Toaster", "section", "The region toasts appear in, watched by assistive technology."),
			Anatomy("Toast", "div", "One message, with the status role; alert for errors."),
			Anatomy("Indicator", "span", "The type's icon, or a spinner for loading toasts."),
			Anatomy("Title and description", "div", "The message and its detail."),
			Anatomy("Action and close buttons", "button", "Optional buttons that close the toast."),
			Anatomy("ToastTrigger", "any", "An element that creates a toast built in Go when clicked."),
		},
		Keyboard: []KeyBinding{
			Keystroke("F8", "Moves focus to the toaster."),
			Keystroke("Tab", "Moves focus to the action and close buttons of the toasts."),
			Keystroke("Escape", "Closes the focused toast."),
		},
		Accessibility: []string{
			"The toaster is a labelled region with aria-live polite, so new toasts are announced without moving focus; error toasts have the alert role and are announced at once.",
			"Toasts wait while the pointer or focus is on them, or the page is hidden, so they can be read and acted on.",
			"Do not put the only way to do something in a toast: it leaves. An action in a toast is a shortcut.",
			"Client code creates toasts with a gomix-toast event, such as $dispatch('gomix-toast', {title: 'Saved', type: 'success'}), or an HX-Trigger header from htmx.",
		},
	})
}

// toaster is the one region on this page that the examples' toasts go to.
func toaster() *ToasterComponent {
	return Toaster().PlacementBottomEnd()
}

func basicToast() IsComponent {
	return Div(
		ToastTrigger(Button(Text("Show a toast")), Toast("Your changes are saved.")),
		toaster(),
	)
}

func toastTypes() IsComponent {
	return Div(
		ToastTrigger(Button(Text("Info")).VariantOutline(), Toast("A new version is available.")),
		ToastTrigger(Button(Text("Success")).VariantOutline(), Toast("Profile saved").Description("Your changes are live.").TypeSuccess()),
		ToastTrigger(Button(Text("Warning")).VariantOutline(), Toast("Storage almost full").TypeWarning()),
		ToastTrigger(Button(Text("Error")).VariantOutline(), Toast("Upload failed").Description("The file is too large.").TypeError()),
		ToastTrigger(Button(Text("Loading")).VariantOutline(), Toast("Uploading…").TypeLoading().Closable()),
	).Element().Style(CssFlex(), FlexWrap(), Gap(3))
}

func toastWithAction() IsComponent {
	return ToastTrigger(
		Button(Text("Delete message")).VariantOutline().PaletteRed(),
		Toast("Message deleted").Action("Undo", "undo-delete").Duration(8*time.Second),
	)
}

func persistentToast() IsComponent {
	return ToastTrigger(
		Button(Text("Show a persistent toast")).VariantOutline(),
		Toast("Your session ends soon").Description("Save your work.").TypeWarning().Persistent().Closable(),
	)
}

func renderedToast() IsComponent {
	return Toast("Signed in as Ada").Description("Rendered by the server, outside a toaster, so it stays.").TypeSuccess().Closable()
}
