package component

import "time"

func init() {
	Register(ComponentPage{
		Name:        "Clipboard",
		Summary:     "A value, such as a link or a command, with a button that copies it.",
		AlsoKnownAs: []string{"Copy button", "Copy to clipboard"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicClipboard),
			Demonstrate("With an input", clipboardWithInput),
			Demonstrate("With value text", clipboardWithValueText),
			Demonstrate("Trigger with words", clipboardWithWords),
			Demonstrate("Sizes", clipboardSizes),
			Demonstrate("Timeout", clipboardTimeout),
		},
		Parts: []AnatomyPart{
			Anatomy("Clipboard", "div", "Holds the value and the parts."),
			Anatomy("ClipboardLabel", "label", "Names the input."),
			Anatomy("ClipboardControl", "div", "Lays out the input and the trigger side by side."),
			Anatomy("ClipboardInput", "input", "Shows the value in a read-only field."),
			Anatomy("ClipboardValueText", "span", "Shows the value as text."),
			Anatomy("ClipboardTrigger", "button", "Copies the value."),
			Anatomy("ClipboardIndicator", "span", "A copy icon that becomes a check mark after a copy."),
			Anatomy("status", "span", "A polite live region that announces \"Copied\"."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Enter, Space", "Copies the value when the trigger has focus."),
		},
		Accessibility: []string{
			"The trigger is a native button named \"Copy to clipboard\" unless it shows its own words or is given a label.",
			"After a copy, a polite live region announces \"Copied\", so screen reader users know it worked without moving focus.",
			"The input is read-only, so the value can still be selected and copied by hand.",
		},
	})
}

func basicClipboard() IsComponent {
	return Clipboard("https://gomix.raitucarp.name", ClipboardTrigger())
}

func clipboardWithInput() IsComponent {
	return Clipboard("go get github.com/raitucarp/gomix",
		ClipboardLabel(Text("Install")).For("install-command"),
		ClipboardControl(ClipboardInput().Id("install-command"), ClipboardTrigger()),
	).Component().MaxW(96)
}

func clipboardWithValueText() IsComponent {
	return Clipboard("npm create gomix@latest",
		ClipboardControl(ClipboardValueText(), ClipboardTrigger().Label("Copy the command")),
	).SizeSmall()
}

func clipboardWithWords() IsComponent {
	return Clipboard("SUMMER-2026",
		ClipboardTrigger(
			ClipboardIndicator().Copied(Icon(LuCheck()), Text("Copied")),
			Text("Copy code"),
		).Label("Copy the discount code SUMMER-2026"),
	).PaletteGreen()
}

func clipboardSizes() IsComponent {
	return Div(
		Clipboard("gomix", ClipboardControl(ClipboardInput().Label("Extra small"), ClipboardTrigger())).SizeExtraSmall(),
		Clipboard("gomix", ClipboardControl(ClipboardInput().Label("Small"), ClipboardTrigger())).SizeSmall(),
		Clipboard("gomix", ClipboardControl(ClipboardInput().Label("Medium"), ClipboardTrigger())).SizeMedium(),
		Clipboard("gomix", ClipboardControl(ClipboardInput().Label("Large"), ClipboardTrigger())).SizeLarge(),
	).Element().Style(CssGrid(), Gap(3), MaxW(96))
}

func clipboardTimeout() IsComponent {
	return Clipboard("ed25519 AAAAC3NzaC1lZDI1NTE5AAAAI",
		ClipboardControl(ClipboardInput().Label("Public key"), ClipboardTrigger()),
	).Timeout(5 * time.Second).CopiedMessage("Public key copied").Component().MaxW(96)
}
