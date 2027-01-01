package element

// AriaLiveness is how eagerly changes to a live region are read out, set with AriaLive.
type AriaLiveness string

const (
	// AriaLivenessOff: changes are not read out.
	AriaLivenessOff AriaLiveness = "off"
	// AriaLivenessPolite: changes are read out when the reader is idle.
	AriaLivenessPolite AriaLiveness = "polite"
	// AriaLivenessAssertive: changes are read out at once.
	AriaLivenessAssertive AriaLiveness = "assertive"
)

// AriaLive says how eagerly changes to a live region are read out.
func (e *HtmlElement) AriaLive(liveness AriaLiveness) *HtmlElement {
	return e.aria(ariaPropertyLive, string(liveness))
}

// AriaOrientation is whether an element runs across or down, set with AriaOrientation.
type AriaOrientation string

const (
	// AriaOrientationHorizontal: the element runs across.
	AriaOrientationHorizontal AriaOrientation = "horizontal"
	// AriaOrientationVertical: the element runs down.
	AriaOrientationVertical AriaOrientation = "vertical"
)

// AriaOrientation says whether an element runs across or down.
func (e *HtmlElement) AriaOrientation(orientation AriaOrientation) *HtmlElement {
	return e.aria(ariaPropertyOrientation, string(orientation))
}

// AriaCurrent is which kind of current item an element is, set with AriaCurrent.
type AriaCurrent string

const (
	// AriaCurrentPage: the page being read.
	AriaCurrentPage AriaCurrent = "page"
	// AriaCurrentStep: the step of a process the reader is on.
	AriaCurrentStep AriaCurrent = "step"
	// AriaCurrentLocation: the place shown, as in a flow chart.
	AriaCurrentLocation AriaCurrent = "location"
	// AriaCurrentDate: today, in a calendar.
	AriaCurrentDate AriaCurrent = "date"
	// AriaCurrentTime: the time now, in a timetable.
	AriaCurrentTime AriaCurrent = "time"
	// AriaCurrentItem: the current item of a set.
	AriaCurrentItem AriaCurrent = "true"
)

// AriaCurrent says which kind of current item an element is.
func (e *HtmlElement) AriaCurrent(current AriaCurrent) *HtmlElement {
	return e.aria(ariaPropertyCurrent, string(current))
}

// AriaPopup is the kind of popup an element opens, set with AriaHasPopup.
type AriaPopup string

const (
	// AriaPopupMenu: a menu.
	AriaPopupMenu AriaPopup = "menu"
	// AriaPopupListBox: a list box.
	AriaPopupListBox AriaPopup = "listbox"
	// AriaPopupTree: a tree.
	AriaPopupTree AriaPopup = "tree"
	// AriaPopupGrid: a grid.
	AriaPopupGrid AriaPopup = "grid"
	// AriaPopupDialog: a dialog.
	AriaPopupDialog AriaPopup = "dialog"
)

// AriaHasPopup says the kind of popup an element opens.
func (e *HtmlElement) AriaHasPopup(popup AriaPopup) *HtmlElement {
	return e.aria(ariaPropertyHasPopup, string(popup))
}

// AriaSorting is how a column is sorted, set with AriaSort.
type AriaSorting string

const (
	// AriaSortingAscending: from the smallest value up.
	AriaSortingAscending AriaSorting = "ascending"
	// AriaSortingDescending: from the largest value down.
	AriaSortingDescending AriaSorting = "descending"
	// AriaSortingOther: in some other order.
	AriaSortingOther AriaSorting = "other"
	// AriaSortingNone: not sorted.
	AriaSortingNone AriaSorting = "none"
)

// AriaSort says how a column is sorted.
func (e *HtmlElement) AriaSort(sorting AriaSorting) *HtmlElement {
	return e.aria(ariaPropertySort, string(sorting))
}

// AriaCompletion is how a text box suggests what the user may be typing, set with AriaAutoComplete.
type AriaCompletion string

const (
	// AriaCompletionInline: the rest of the value is suggested in the box.
	AriaCompletionInline AriaCompletion = "inline"
	// AriaCompletionList: values are suggested in a list.
	AriaCompletionList AriaCompletion = "list"
	// AriaCompletionBoth: in the box and in a list.
	AriaCompletionBoth AriaCompletion = "both"
	// AriaCompletionNone: nothing is suggested.
	AriaCompletionNone AriaCompletion = "none"
)

// AriaAutoComplete says how a text box suggests what the user may be typing.
func (e *HtmlElement) AriaAutoComplete(completion AriaCompletion) *HtmlElement {
	return e.aria(ariaPropertyAutoComplete, string(completion))
}

// AriaRelevance is a kind of change to a live region that is read out,
// added with AriaRelevant.
type AriaRelevance string

const (
	// AriaRelevanceAdditions: elements added to the region.
	AriaRelevanceAdditions AriaRelevance = "additions"
	// AriaRelevanceRemovals: elements taken out of the region.
	AriaRelevanceRemovals AriaRelevance = "removals"
	// AriaRelevanceText: text added to the region.
	AriaRelevanceText AriaRelevance = "text"
	// AriaRelevanceAll: every change.
	AriaRelevanceAll AriaRelevance = "all"
)

// AriaRelevant adds a kind of change to those read out in a live region,
// so calls chain: AriaRelevantAdditions().AriaRelevantText().
func (e *HtmlElement) AriaRelevant(relevance AriaRelevance) *HtmlElement {
	return e.aria(ariaPropertyRelevant, addToken(e.GetAttribute("aria-"+string(ariaPropertyRelevant)), string(relevance)))
}
