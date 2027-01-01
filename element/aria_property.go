package element

// ariaProperty is a WAI-ARIA state or property, written as the aria-
// attribute of its name. Each has a method of its own, which sets it.
type ariaProperty string

const (
	// ariaPropertyActiveDescendant is the descendant that has focus while the element keeps it, such as the highlighted option of a combobox.
	ariaPropertyActiveDescendant ariaProperty = "activedescendant"
	// ariaPropertyAtomic is whether a live region is read out whole when part of it changes.
	ariaPropertyAtomic ariaProperty = "atomic"
	// ariaPropertyAutoComplete is how a text box suggests what the user may be typing.
	ariaPropertyAutoComplete ariaProperty = "autocomplete"
	// ariaPropertyBrailleLabel is the label a braille display shows.
	ariaPropertyBrailleLabel ariaProperty = "braillelabel"
	// ariaPropertyBrailleRoleDescription is the role a braille display shows.
	ariaPropertyBrailleRoleDescription ariaProperty = "brailleroledescription"
	// ariaPropertyBusy is whether the element is being changed, so assistive technology waits.
	ariaPropertyBusy ariaProperty = "busy"
	// ariaPropertyChecked is whether a checkbox, radio or switch is checked.
	ariaPropertyChecked ariaProperty = "checked"
	// ariaPropertyColumnCount is how many columns a table or grid has in all.
	ariaPropertyColumnCount ariaProperty = "colcount"
	// ariaPropertyColumnIndex is which column a cell is in.
	ariaPropertyColumnIndex ariaProperty = "colindex"
	// ariaPropertyColumnIndexText is which column a cell is in, in words.
	ariaPropertyColumnIndexText ariaProperty = "colindextext"
	// ariaPropertyColumnSpan is how many columns a cell spans.
	ariaPropertyColumnSpan ariaProperty = "colspan"
	// ariaPropertyControls is the elements whose content or presence the element controls.
	ariaPropertyControls ariaProperty = "controls"
	// ariaPropertyCurrent is which item of a set is the current one, such as the page of a navigation.
	ariaPropertyCurrent ariaProperty = "current"
	// ariaPropertyDescribedBy is the elements that describe the element.
	ariaPropertyDescribedBy ariaProperty = "describedby"
	// ariaPropertyDescription is a description of the element, in words.
	ariaPropertyDescription ariaProperty = "description"
	// ariaPropertyDetails is the elements that give details of the element.
	ariaPropertyDetails ariaProperty = "details"
	// ariaPropertyDisabled is whether the element can be used.
	ariaPropertyDisabled ariaProperty = "disabled"
	// ariaPropertyErrorMessage is the element that says what is wrong with the value.
	ariaPropertyErrorMessage ariaProperty = "errormessage"
	// ariaPropertyExpanded is whether what the element controls is shown.
	ariaPropertyExpanded ariaProperty = "expanded"
	// ariaPropertyFlowTo is the element to read next.
	ariaPropertyFlowTo ariaProperty = "flowto"
	// ariaPropertyHasPopup is the kind of popup the element opens.
	ariaPropertyHasPopup ariaProperty = "haspopup"
	// ariaPropertyHidden is whether the element is hidden from assistive technology.
	ariaPropertyHidden ariaProperty = "hidden"
	// ariaPropertyInvalid is whether the value is wrong.
	ariaPropertyInvalid ariaProperty = "invalid"
	// ariaPropertyKeyShortcuts is the keys that activate or focus the element.
	ariaPropertyKeyShortcuts ariaProperty = "keyshortcuts"
	// ariaPropertyLabel is the name of the element, in words.
	ariaPropertyLabel ariaProperty = "label"
	// ariaPropertyLabelledBy is the elements whose text names the element.
	ariaPropertyLabelledBy ariaProperty = "labelledby"
	// ariaPropertyLevel is how deep a heading, tree item or list item is.
	ariaPropertyLevel ariaProperty = "level"
	// ariaPropertyLive is how eagerly changes to a live region are read out.
	ariaPropertyLive ariaProperty = "live"
	// ariaPropertyModal is whether a dialog keeps the rest of the page out of reach.
	ariaPropertyModal ariaProperty = "modal"
	// ariaPropertyMultiline is whether a text box takes more than one line.
	ariaPropertyMultiline ariaProperty = "multiline"
	// ariaPropertyMultiselectable is whether more than one item can be chosen.
	ariaPropertyMultiselectable ariaProperty = "multiselectable"
	// ariaPropertyOrientation is whether the element runs across or down.
	ariaPropertyOrientation ariaProperty = "orientation"
	// ariaPropertyOwns is the elements that belong to the element, though they stand elsewhere in the page.
	ariaPropertyOwns ariaProperty = "owns"
	// ariaPropertyPlaceholder is a hint of what to type, while the value is empty.
	ariaPropertyPlaceholder ariaProperty = "placeholder"
	// ariaPropertyPositionInSet is the place of an item in its set.
	ariaPropertyPositionInSet ariaProperty = "posinset"
	// ariaPropertyPressed is whether a toggle button is pressed.
	ariaPropertyPressed ariaProperty = "pressed"
	// ariaPropertyReadOnly is whether the value can be read but not changed.
	ariaPropertyReadOnly ariaProperty = "readonly"
	// ariaPropertyRelevant is which changes to a live region are read out.
	ariaPropertyRelevant ariaProperty = "relevant"
	// ariaPropertyRequired is whether a value must be given.
	ariaPropertyRequired ariaProperty = "required"
	// ariaPropertyRoleDescription is what the element is, in words of the page.
	ariaPropertyRoleDescription ariaProperty = "roledescription"
	// ariaPropertyRowCount is how many rows a table or grid has in all.
	ariaPropertyRowCount ariaProperty = "rowcount"
	// ariaPropertyRowIndex is which row a cell or row is.
	ariaPropertyRowIndex ariaProperty = "rowindex"
	// ariaPropertyRowIndexText is which row a cell or row is, in words.
	ariaPropertyRowIndexText ariaProperty = "rowindextext"
	// ariaPropertyRowSpan is how many rows a cell spans.
	ariaPropertyRowSpan ariaProperty = "rowspan"
	// ariaPropertySelected is whether an option, tab or cell is chosen.
	ariaPropertySelected ariaProperty = "selected"
	// ariaPropertySetSize is how many items the set of an item has.
	ariaPropertySetSize ariaProperty = "setsize"
	// ariaPropertySort is how a column is sorted.
	ariaPropertySort ariaProperty = "sort"
	// ariaPropertyValueMaximum is the largest value of a range.
	ariaPropertyValueMaximum ariaProperty = "valuemax"
	// ariaPropertyValueMinimum is the smallest value of a range.
	ariaPropertyValueMinimum ariaProperty = "valuemin"
	// ariaPropertyValueNow is the value of a range now.
	ariaPropertyValueNow ariaProperty = "valuenow"
	// ariaPropertyValueText is the value of a range, in words.
	ariaPropertyValueText ariaProperty = "valuetext"
)
