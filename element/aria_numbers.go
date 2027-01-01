package element

import "strconv"

// AriaColumnCount says how many columns a table or grid has in all.
func (e *HtmlElement) AriaColumnCount(count int) *HtmlElement {
	return e.aria(ariaPropertyColumnCount, strconv.Itoa(count))
}

// AriaColumnIndex says which column a cell is in, counting from 1.
func (e *HtmlElement) AriaColumnIndex(count int) *HtmlElement {
	return e.aria(ariaPropertyColumnIndex, strconv.Itoa(count))
}

// AriaColumnSpan says how many columns a cell spans.
func (e *HtmlElement) AriaColumnSpan(count int) *HtmlElement {
	return e.aria(ariaPropertyColumnSpan, strconv.Itoa(count))
}

// AriaLevel says how deep a heading, tree item or list item is, counting from 1.
func (e *HtmlElement) AriaLevel(count int) *HtmlElement {
	return e.aria(ariaPropertyLevel, strconv.Itoa(count))
}

// AriaPositionInSet says the place of an item in its set, counting from 1.
func (e *HtmlElement) AriaPositionInSet(count int) *HtmlElement {
	return e.aria(ariaPropertyPositionInSet, strconv.Itoa(count))
}

// AriaRowCount says how many rows a table or grid has in all.
func (e *HtmlElement) AriaRowCount(count int) *HtmlElement {
	return e.aria(ariaPropertyRowCount, strconv.Itoa(count))
}

// AriaRowIndex says which row a cell or row is, counting from 1.
func (e *HtmlElement) AriaRowIndex(count int) *HtmlElement {
	return e.aria(ariaPropertyRowIndex, strconv.Itoa(count))
}

// AriaRowSpan says how many rows a cell spans.
func (e *HtmlElement) AriaRowSpan(count int) *HtmlElement {
	return e.aria(ariaPropertyRowSpan, strconv.Itoa(count))
}

// AriaSetSize says how many items the set of an item has.
func (e *HtmlElement) AriaSetSize(count int) *HtmlElement {
	return e.aria(ariaPropertySetSize, strconv.Itoa(count))
}

// AriaValueMaximum says the largest value of a range.
func (e *HtmlElement) AriaValueMaximum(value float64) *HtmlElement {
	return e.aria(ariaPropertyValueMaximum, strconv.FormatFloat(value, 'f', -1, 64))
}

// AriaValueMinimum says the smallest value of a range.
func (e *HtmlElement) AriaValueMinimum(value float64) *HtmlElement {
	return e.aria(ariaPropertyValueMinimum, strconv.FormatFloat(value, 'f', -1, 64))
}

// AriaValueNow says the value of a range now.
func (e *HtmlElement) AriaValueNow(value float64) *HtmlElement {
	return e.aria(ariaPropertyValueNow, strconv.FormatFloat(value, 'f', -1, 64))
}
