package value

// SystemColor is a colour the reader's system chooses, such as the colour
// of highlighted text. In forced-colours mode (Windows High Contrast) the
// browser replaces a page's colours with these, so styles written for that
// mode use them to stay in the reader's palette.
type SystemColor string

// The system colours of CSS Color Module Level 4.
const (
	// SystemCanvas is the background of a document.
	SystemCanvas SystemColor = "Canvas"
	// SystemCanvasText is text on SystemCanvas.
	SystemCanvasText SystemColor = "CanvasText"
	// SystemLinkText is the text of a link not yet visited.
	SystemLinkText SystemColor = "LinkText"
	// SystemVisitedText is the text of a visited link.
	SystemVisitedText SystemColor = "VisitedText"
	// SystemActiveText is the text of a link being activated.
	SystemActiveText SystemColor = "ActiveText"
	// SystemButtonFace is the background of a button.
	SystemButtonFace SystemColor = "ButtonFace"
	// SystemButtonText is text on SystemButtonFace.
	SystemButtonText SystemColor = "ButtonText"
	// SystemButtonBorder is the border of a button.
	SystemButtonBorder SystemColor = "ButtonBorder"
	// SystemField is the background of an input field.
	SystemField SystemColor = "Field"
	// SystemFieldText is text in an input field.
	SystemFieldText SystemColor = "FieldText"
	// SystemHighlight is the background of selected text and items.
	SystemHighlight SystemColor = "Highlight"
	// SystemHighlightText is text on SystemHighlight.
	SystemHighlightText SystemColor = "HighlightText"
	// SystemSelectedItem is the background of a selected item, such as a
	// checked checkbox.
	SystemSelectedItem SystemColor = "SelectedItem"
	// SystemSelectedItemText is text on SystemSelectedItem.
	SystemSelectedItemText SystemColor = "SelectedItemText"
	// SystemMark is the background of marked text.
	SystemMark SystemColor = "Mark"
	// SystemMarkText is text on SystemMark.
	SystemMarkText SystemColor = "MarkText"
	// SystemGrayText is the text of disabled controls.
	SystemGrayText SystemColor = "GrayText"
	// SystemAccentColor is the background of accented controls.
	SystemAccentColor SystemColor = "AccentColor"
	// SystemAccentColorText is text on SystemAccentColor.
	SystemAccentColorText SystemColor = "AccentColorText"
)

// Value returns the colour's keyword.
func (color SystemColor) Value() string { return string(color) }
